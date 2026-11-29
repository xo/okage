//! The Rust oracle of the port of filtra (D108).
//!
//! It reads one question as JSON on each line of its input and writes one
//! answer for each: four bytes with the length of the answer, little-endian,
//! then the answer. The first byte of an answer is 0 for a result, 1 for an
//! error and 2 for a panic of filtra. The rest is the result, or the message.
//! There are two kinds of question:
//!
//! 1. "parse": an SVG file of the tests of filtra. The oracle parses it with
//!    tests/src/svg.rs of filtra and answers with the document as JSON: its
//!    size, its transform, its shapes as SVG path data, and its filter.
//! 2. "apply": premultiplied RGBA8 pixels, a transform, a filter, and the
//!    pixels of the nodes of feImage. The oracle applies the filter with
//!    filtra::apply and answers with the pixels.
//!
//! A float is the 32 bits of an f32 as a number, so that no value changes
//! between Go and Rust. An input is -1 for SourceGraphic, -2 for SourceAlpha
//! and the index of a node otherwise.

#[path = "../../../../.cache/filtra/upstream/tests/src/svg.rs"]
#[allow(dead_code, unreachable_pub)]
mod svg;

use std::io::{self, BufRead, Write};
use std::panic::{self, AssertUnwindSafe};

use base64::Engine;
use base64::engine::general_purpose::STANDARD;
use filtra::cpu::{BufferPool, PixmapMut};
use filtra::types::{
    Blend, BlendMode, Color, ColorChannel, ColorInterpolation, ColorMatrix, ComponentTransfer,
    Composite, CompositeOperator, ConvolveMatrix, DiffuseLighting, DisplacementMap, DistantLight,
    DropShadow, EdgeMode, Filter, Flood, GaussianBlur, Input, LightSource, Merge, Morphology,
    MorphologyOperator, Node, Offset, PointLight, Primitive, Rect, SpecularLighting, SpotLight,
    Subregion, Tile, TransferFunction, Turbulence, TurbulenceType,
};
use filtra::{IntRect, Transform};
use serde::{Deserialize, Serialize};

#[derive(Deserialize)]
struct Question {
    kind: String,
    #[serde(default)]
    svg: String,
    #[serde(default)]
    width: u32,
    #[serde(default)]
    height: u32,
    #[serde(default)]
    transform: [u32; 4],
    #[serde(default)]
    pixels: String,
    #[serde(default)]
    filter: Option<FilterJ>,
    #[serde(default)]
    images: Vec<ImageJ>,
}

#[derive(Deserialize)]
struct ImageJ {
    node: usize,
    rect: [i32; 4],
    data: String,
}

#[derive(Serialize, Deserialize, Default)]
struct FilterJ {
    region: [u32; 4],
    #[serde(default)]
    nodes: Vec<NodeJ>,
}

#[derive(Serialize, Deserialize, Default)]
struct NodeJ {
    k: String,
    #[serde(default)]
    f: Vec<u32>,
    #[serde(default)]
    i: Vec<i64>,
    #[serde(default)]
    v: Vec<u32>,
    #[serde(default)]
    t: Vec<FuncJ>,
    #[serde(default)]
    light: Option<LightJ>,
    #[serde(default)]
    inputs: Vec<i64>,
    sub: [Option<u32>; 4],
    ci: u8,
}

#[derive(Serialize, Deserialize, Default)]
struct FuncJ {
    k: u8,
    #[serde(default)]
    f: Vec<u32>,
}

#[derive(Serialize, Deserialize, Default)]
struct LightJ {
    k: u8,
    #[serde(default)]
    f: Vec<u32>,
    cone: Option<u32>,
}

#[derive(Serialize)]
struct DocumentJ {
    width: u32,
    height: u32,
    transform: [u32; 4],
    shapes: Vec<ShapeJ>,
    filter: Option<FilterJ>,
    images: Vec<Vec<ShapeJ>>,
}

#[derive(Serialize)]
struct ShapeJ {
    d: String,
    color: [u32; 4],
}

fn main() {
    // A panic of filtra is an answer, so its message only goes to the answer.
    panic::set_hook(Box::new(|_| {}));
    let stdin = io::stdin();
    let mut out = io::BufWriter::new(io::stdout().lock());
    for line in stdin.lock().lines() {
        let line = line.expect("reading a question");
        let answer = match serde_json::from_str::<Question>(&line) {
            Ok(question) => answer(&question),
            Err(err) => error(1, &format!("the question is not valid: {err}")),
        };
        out.write_all(&(answer.len() as u32).to_le_bytes()).unwrap();
        out.write_all(&answer).unwrap();
    }
    out.flush().unwrap();
}

fn error(code: u8, message: &str) -> Vec<u8> {
    let mut b = vec![code];
    b.extend_from_slice(message.as_bytes());
    b
}

fn answer(q: &Question) -> Vec<u8> {
    let result = panic::catch_unwind(AssertUnwindSafe(|| match q.kind.as_str() {
        "parse" => parse(&q.svg),
        "apply" => apply(q),
        other => Err(format!("unknown kind {other}")),
    }));
    match result {
        Ok(Ok(mut b)) => {
            b.insert(0, 0);
            b
        }
        Ok(Err(message)) => error(1, &message),
        Err(payload) => {
            let message = payload
                .downcast_ref::<String>()
                .cloned()
                .or_else(|| payload.downcast_ref::<&str>().map(|s| s.to_string()))
                .unwrap_or_default();
            error(2, &message)
        }
    }
}

fn parse(text: &str) -> Result<Vec<u8>, String> {
    let document = svg::parse(text);
    let mut images = Vec::new();
    let filter = document.filter.map(|filter| {
        filter_json(&filter, |shapes| {
            images.push(shapes.iter().map(shape_json).collect());
            images.len() as i64 - 1
        })
    });
    let t = document.transform;
    let doc = DocumentJ {
        width: document.width,
        height: document.height,
        transform: [t.sx, t.sy, t.tx, t.ty].map(f32::to_bits),
        shapes: document.shapes.iter().map(shape_json).collect(),
        filter,
        images,
    };
    serde_json::to_vec(&doc).map_err(|e| e.to_string())
}

fn shape_json(shape: &svg::Shape) -> ShapeJ {
    let c = shape.color;
    ShapeJ {
        d: shape.path.to_svg(),
        color: [c.r, c.g, c.b, c.a].map(f32::to_bits),
    }
}

fn apply(q: &Question) -> Result<Vec<u8>, String> {
    let mut pixels = STANDARD.decode(&q.pixels).map_err(|e| e.to_string())?;
    let filter = filter_from_json(q.filter.as_ref().ok_or("no filter")?)?;
    let mut images = Vec::new();
    for image in &q.images {
        let data = STANDARD.decode(&image.data).map_err(|e| e.to_string())?;
        images.push((image.node, image.rect, data));
    }
    let [sx, sy, tx, ty] = q.transform.map(f32::from_bits);
    let mut pool = BufferPool::new(4);
    let mut mismatch = None;
    filtra::apply(
        &filter,
        PixmapMut::from_data(&mut pixels, q.width, q.height),
        &mut pool,
        Transform::new(sx, sy, tx, ty),
        |&node, _, rect: IntRect, data: &mut [u8]| {
            let found = images.iter().find(|(n, r, _)| {
                *n == node && *r == [rect.x0, rect.y0, rect.x1, rect.y1]
            });
            match found {
                Some((_, _, image)) if image.len() == data.len() => data.copy_from_slice(image),
                _ => {
                    mismatch = Some(format!(
                        "filtra asks for the image of node {node} in {rect:?}, which okage did not draw"
                    ))
                }
            }
        },
    );
    match mismatch {
        Some(message) => Err(message),
        None => Ok(pixels),
    }
}

fn bits(v: &[u32], i: usize) -> f32 {
    f32::from_bits(v.get(i).copied().unwrap_or(0))
}

fn int(v: &[i64], i: usize) -> i64 {
    v.get(i).copied().unwrap_or(0)
}

fn color(f: &[u32], at: usize) -> Color {
    Color::new(bits(f, at), bits(f, at + 1), bits(f, at + 2), bits(f, at + 3))
}

fn edge_mode(i: i64) -> EdgeMode {
    match i {
        0 => EdgeMode::Duplicate,
        1 => EdgeMode::Wrap,
        2 => EdgeMode::Mirror,
        _ => EdgeMode::None,
    }
}

fn blend_mode(i: i64) -> BlendMode {
    use BlendMode::*;
    [
        Normal, Multiply, Screen, Overlay, Darken, Lighten, ColorDodge, ColorBurn, HardLight,
        SoftLight, Difference, Exclusion, Hue, Saturation, Color, Luminosity,
    ][i as usize % 16]
}

fn channel(i: i64) -> ColorChannel {
    [ColorChannel::R, ColorChannel::G, ColorChannel::B, ColorChannel::A][i as usize % 4]
}

fn light_from_json(l: &LightJ) -> LightSource {
    let f = &l.f;
    match l.k {
        0 => LightSource::Distant(DistantLight {
            azimuth: bits(f, 0),
            elevation: bits(f, 1),
        }),
        1 => LightSource::Point(PointLight {
            x: bits(f, 0),
            y: bits(f, 1),
            z: bits(f, 2),
        }),
        _ => LightSource::Spot(SpotLight {
            x: bits(f, 0),
            y: bits(f, 1),
            z: bits(f, 2),
            points_at_x: bits(f, 3),
            points_at_y: bits(f, 4),
            points_at_z: bits(f, 5),
            specular_exponent: bits(f, 6),
            limiting_cone_angle: l.cone.map(f32::from_bits),
        }),
    }
}

fn func_from_json(t: &FuncJ) -> TransferFunction {
    let values = || t.f.iter().copied().map(f32::from_bits).collect();
    match t.k {
        1 => TransferFunction::Table(values()),
        2 => TransferFunction::Discrete(values()),
        3 => TransferFunction::Linear {
            slope: bits(&t.f, 0),
            intercept: bits(&t.f, 1),
        },
        4 => TransferFunction::Gamma {
            amplitude: bits(&t.f, 0),
            exponent: bits(&t.f, 1),
            offset: bits(&t.f, 2),
        },
        _ => TransferFunction::Identity,
    }
}

fn filter_from_json(j: &FilterJ) -> Result<Filter<usize>, String> {
    let [x, y, w, h] = j.region.map(f32::from_bits);
    let mut filter = Filter::new(Rect::new(x, y, w, h));
    for (index, n) in j.nodes.iter().enumerate() {
        let (f, i) = (&n.f, &n.i);
        let primitive = match n.k.as_str() {
            "blend" => Primitive::Blend(Blend {
                mode: blend_mode(int(i, 0)),
                no_composite: int(i, 1) != 0,
            }),
            "color_matrix" => Primitive::ColorMatrix(match int(i, 0) {
                0 => ColorMatrix::Matrix(core::array::from_fn(|k| bits(f, k))),
                1 => ColorMatrix::Saturate(bits(f, 0)),
                2 => ColorMatrix::HueRotate(bits(f, 0)),
                _ => ColorMatrix::LuminanceToAlpha,
            }),
            "component_transfer" => {
                let get = |k: usize| n.t.get(k).map(func_from_json).unwrap_or_default();
                Primitive::ComponentTransfer(ComponentTransfer {
                    red: get(0),
                    green: get(1),
                    blue: get(2),
                    alpha: get(3),
                })
            }
            "composite" => Primitive::Composite(Composite {
                operator: match int(i, 0) {
                    1 => CompositeOperator::In,
                    2 => CompositeOperator::Out,
                    3 => CompositeOperator::Atop,
                    4 => CompositeOperator::Xor,
                    5 => CompositeOperator::Lighter,
                    6 => CompositeOperator::Arithmetic {
                        k1: bits(f, 0),
                        k2: bits(f, 1),
                        k3: bits(f, 2),
                        k4: bits(f, 3),
                    },
                    _ => CompositeOperator::Over,
                },
            }),
            "convolve_matrix" => Primitive::ConvolveMatrix(ConvolveMatrix {
                order_x: int(i, 0) as u32,
                order_y: int(i, 1) as u32,
                kernel: n.v.iter().copied().map(f32::from_bits).collect(),
                divisor: (int(i, 2) != 0).then(|| bits(f, 0)),
                bias: bits(f, 1),
                target_x: (int(i, 3) != 0).then(|| int(i, 4) as i32),
                target_y: (int(i, 5) != 0).then(|| int(i, 6) as i32),
                edge_mode: edge_mode(int(i, 7)),
                kernel_unit_length: None,
                preserve_alpha: int(i, 8) != 0,
            }),
            "diffuse_lighting" => Primitive::DiffuseLighting(DiffuseLighting {
                surface_scale: bits(f, 0),
                diffuse_constant: bits(f, 1),
                kernel_unit_length: None,
                lighting_color: color(f, 2),
                light_source: light_from_json(n.light.as_ref().ok_or("no light")?),
            }),
            "specular_lighting" => Primitive::SpecularLighting(SpecularLighting {
                surface_scale: bits(f, 0),
                specular_constant: bits(f, 1),
                specular_exponent: bits(f, 2),
                kernel_unit_length: None,
                lighting_color: color(f, 3),
                light_source: light_from_json(n.light.as_ref().ok_or("no light")?),
            }),
            "displacement_map" => Primitive::DisplacementMap(DisplacementMap {
                scale: bits(f, 0),
                x_channel: channel(int(i, 0)),
                y_channel: channel(int(i, 1)),
            }),
            "drop_shadow" => Primitive::DropShadow(DropShadow {
                dx: bits(f, 0),
                dy: bits(f, 1),
                std_dev_x: bits(f, 2),
                std_dev_y: bits(f, 3),
                color: color(f, 4),
                opacity: bits(f, 8),
            }),
            "flood" => Primitive::Flood(Flood {
                color: color(f, 0),
                opacity: bits(f, 4),
            }),
            "gaussian_blur" => Primitive::GaussianBlur(GaussianBlur {
                std_dev_x: bits(f, 0),
                std_dev_y: bits(f, 1),
                edge_mode: edge_mode(int(i, 0)),
            }),
            // The content of an image is the index of its node, which the Go test draws.
            "image" => Primitive::Image(index),
            "merge" => Primitive::Merge(Merge),
            "morphology" => Primitive::Morphology(Morphology {
                operator: if int(i, 0) == 1 {
                    MorphologyOperator::Dilate
                } else {
                    MorphologyOperator::Erode
                },
                radius_x: bits(f, 0),
                radius_y: bits(f, 1),
            }),
            "offset" => Primitive::Offset(Offset {
                dx: bits(f, 0),
                dy: bits(f, 1),
            }),
            "tile" => Primitive::Tile(Tile),
            "turbulence" => Primitive::Turbulence(Turbulence {
                base_frequency_x: bits(f, 0),
                base_frequency_y: bits(f, 1),
                num_octaves: int(i, 0) as i32,
                seed: bits(f, 2),
                stitch_tiles: int(i, 1) != 0,
                kind: if int(i, 2) == 0 {
                    TurbulenceType::FractalNoise
                } else {
                    TurbulenceType::Turbulence
                },
            }),
            other => return Err(format!("unknown primitive {other}")),
        };
        let inputs = n.inputs.iter().map(|&input| match input {
            -1 => Input::SourceGraphic,
            -2 => Input::SourceAlpha,
            index => Input::Result(index as usize),
        });
        let mut node = Node::new(primitive, inputs);
        let [x, y, width, height] = n.sub.map(|v| v.map(f32::from_bits));
        node.subregion = Subregion {
            x,
            y,
            width,
            height,
        };
        node.color_interpolation = match n.ci {
            0 => ColorInterpolation::Auto,
            1 => ColorInterpolation::Srgb,
            _ => ColorInterpolation::LinearRgb,
        };
        filter.push(node);
    }
    Ok(filter)
}

fn filter_json<I>(filter: &Filter<I>, mut image: impl FnMut(&I) -> i64) -> FilterJ {
    let r = filter.region;
    let b = f32::to_bits;
    let nodes = filter
        .nodes()
        .iter()
        .map(|node| {
            let mut n = NodeJ::default();
            let color = |c: Color| [c.r, c.g, c.b, c.a].map(b);
            match &node.primitive {
                Primitive::Blend(p) => {
                    n.k = "blend".into();
                    n.i = vec![p.mode as i64, p.no_composite as i64];
                }
                Primitive::ColorMatrix(p) => {
                    n.k = "color_matrix".into();
                    match *p {
                        ColorMatrix::Matrix(m) => {
                            n.i = vec![0];
                            n.f = m.map(b).to_vec();
                        }
                        ColorMatrix::Saturate(v) => {
                            n.i = vec![1];
                            n.f = vec![b(v)];
                        }
                        ColorMatrix::HueRotate(v) => {
                            n.i = vec![2];
                            n.f = vec![b(v)];
                        }
                        ColorMatrix::LuminanceToAlpha => n.i = vec![3],
                    }
                }
                Primitive::ComponentTransfer(p) => {
                    n.k = "component_transfer".into();
                    n.t = [&p.red, &p.green, &p.blue, &p.alpha]
                        .map(|t| match t {
                            TransferFunction::Identity => FuncJ { k: 0, f: vec![] },
                            TransferFunction::Table(v) => FuncJ {
                                k: 1,
                                f: v.iter().copied().map(b).collect(),
                            },
                            TransferFunction::Discrete(v) => FuncJ {
                                k: 2,
                                f: v.iter().copied().map(b).collect(),
                            },
                            TransferFunction::Linear { slope, intercept } => FuncJ {
                                k: 3,
                                f: vec![b(*slope), b(*intercept)],
                            },
                            TransferFunction::Gamma {
                                amplitude,
                                exponent,
                                offset,
                            } => FuncJ {
                                k: 4,
                                f: vec![b(*amplitude), b(*exponent), b(*offset)],
                            },
                        })
                        .into();
                }
                Primitive::Composite(p) => {
                    n.k = "composite".into();
                    let (op, k) = match p.operator {
                        CompositeOperator::Over => (0, [0.0; 4]),
                        CompositeOperator::In => (1, [0.0; 4]),
                        CompositeOperator::Out => (2, [0.0; 4]),
                        CompositeOperator::Atop => (3, [0.0; 4]),
                        CompositeOperator::Xor => (4, [0.0; 4]),
                        CompositeOperator::Lighter => (5, [0.0; 4]),
                        CompositeOperator::Arithmetic { k1, k2, k3, k4 } => (6, [k1, k2, k3, k4]),
                    };
                    n.i = vec![op];
                    n.f = k.map(b).to_vec();
                }
                Primitive::ConvolveMatrix(p) => {
                    n.k = "convolve_matrix".into();
                    n.i = vec![
                        p.order_x.into(),
                        p.order_y.into(),
                        p.divisor.is_some() as i64,
                        p.target_x.is_some() as i64,
                        p.target_x.unwrap_or(0).into(),
                        p.target_y.is_some() as i64,
                        p.target_y.unwrap_or(0).into(),
                        p.edge_mode as i64,
                        p.preserve_alpha as i64,
                    ];
                    n.f = vec![b(p.divisor.unwrap_or(0.0)), b(p.bias)];
                    n.v = p.kernel.iter().copied().map(b).collect();
                }
                Primitive::DiffuseLighting(p) => {
                    n.k = "diffuse_lighting".into();
                    n.f = [b(p.surface_scale), b(p.diffuse_constant)]
                        .into_iter()
                        .chain(color(p.lighting_color))
                        .collect();
                    n.light = Some(light_json(&p.light_source));
                }
                Primitive::SpecularLighting(p) => {
                    n.k = "specular_lighting".into();
                    n.f = [b(p.surface_scale), b(p.specular_constant), b(p.specular_exponent)]
                        .into_iter()
                        .chain(color(p.lighting_color))
                        .collect();
                    n.light = Some(light_json(&p.light_source));
                }
                Primitive::DisplacementMap(p) => {
                    n.k = "displacement_map".into();
                    n.f = vec![b(p.scale)];
                    n.i = vec![p.x_channel as i64, p.y_channel as i64];
                }
                Primitive::DropShadow(p) => {
                    n.k = "drop_shadow".into();
                    n.f = [b(p.dx), b(p.dy), b(p.std_dev_x), b(p.std_dev_y)]
                        .into_iter()
                        .chain(color(p.color))
                        .chain([b(p.opacity)])
                        .collect();
                }
                Primitive::Flood(p) => {
                    n.k = "flood".into();
                    n.f = color(p.color).into_iter().chain([b(p.opacity)]).collect();
                }
                Primitive::GaussianBlur(p) => {
                    n.k = "gaussian_blur".into();
                    n.f = vec![b(p.std_dev_x), b(p.std_dev_y)];
                    n.i = vec![p.edge_mode as i64];
                }
                Primitive::Image(content) => {
                    n.k = "image".into();
                    n.i = vec![image(content)];
                }
                Primitive::Merge(_) => n.k = "merge".into(),
                Primitive::Morphology(p) => {
                    n.k = "morphology".into();
                    n.i = vec![p.operator as i64];
                    n.f = vec![b(p.radius_x), b(p.radius_y)];
                }
                Primitive::Offset(p) => {
                    n.k = "offset".into();
                    n.f = vec![b(p.dx), b(p.dy)];
                }
                Primitive::Tile(_) => n.k = "tile".into(),
                Primitive::Turbulence(p) => {
                    n.k = "turbulence".into();
                    n.f = vec![b(p.base_frequency_x), b(p.base_frequency_y), b(p.seed)];
                    n.i = vec![
                        p.num_octaves.into(),
                        p.stitch_tiles as i64,
                        p.kind as i64,
                    ];
                }
            }
            n.inputs = node
                .inputs
                .iter()
                .map(|input| match input {
                    Input::SourceGraphic => -1,
                    Input::SourceAlpha => -2,
                    Input::Result(i) => *i as i64,
                })
                .collect();
            let s = node.subregion;
            n.sub = [s.x, s.y, s.width, s.height].map(|v| v.map(b));
            n.ci = match node.color_interpolation {
                ColorInterpolation::Auto => 0,
                ColorInterpolation::Srgb => 1,
                ColorInterpolation::LinearRgb => 2,
            };
            n
        })
        .collect();
    FilterJ {
        region: [r.x, r.y, r.width, r.height].map(b),
        nodes,
    }
}

fn light_json(l: &LightSource) -> LightJ {
    let b = f32::to_bits;
    match *l {
        LightSource::Distant(d) => LightJ {
            k: 0,
            f: vec![b(d.azimuth), b(d.elevation)],
            cone: None,
        },
        LightSource::Point(p) => LightJ {
            k: 1,
            f: vec![b(p.x), b(p.y), b(p.z)],
            cone: None,
        },
        LightSource::Spot(s) => LightJ {
            k: 2,
            f: vec![
                b(s.x),
                b(s.y),
                b(s.z),
                b(s.points_at_x),
                b(s.points_at_y),
                b(s.points_at_z),
                b(s.specular_exponent),
            ],
            cone: s.limiting_cone_angle.map(b),
        },
    }
}
