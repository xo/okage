package okage

// This file ports no upstream file. It holds the sentinel errors of okage, and
// of the internal packages that port the crates of svg (D21).

// Error is an error of okage. Each sentinel error of okage is a constant of
// this type, so that a caller can compare it with errors.Is.
type Error string

// Error satisfies the error interface.
func (err Error) Error() string {
	return string(err)
}

// The sentinel errors of okage.
const (
	// ErrDecodingPNG is the error of DecodePNG, LoadPNG, DecodeMaskPNG and
	// LoadMaskPNG when the package image/png, or the file system, returns an
	// error. okage wraps that error with this one. Upstream returns the error
	// of the crate png.
	ErrDecodingPNG Error = "decoding png"

	// ErrEncodingPNG is the error of EncodePNG and SavePNG of a Pixmap and of
	// a Mask when the package image/png, or the file system, returns an
	// error. okage wraps that error with this one. Upstream returns the error
	// of the crate png.
	ErrEncodingPNG Error = "encoding png"

	// ErrUnsupportedPNG is the error of DecodePNG and DecodeMaskPNG for a PNG
	// image that tiny-skia does not support. Upstream gives "unsupported bit
	// depth", "indexed PNG is not supported" and "only grayscale masks are
	// supported".
	ErrUnsupportedPNG Error = "decoding png: unsupported image"

	// ErrInvalidImageSize is the error of DecodePNG and DecodeMaskPNG for an
	// image with a zero width or height. Upstream gives "invalid image size".
	ErrInvalidImageSize Error = "decoding png: invalid image size"

	// ErrImageTooBig is the error of DecodePNG for an image that is larger
	// than a Pixmap can hold. Upstream gives "image is too big".
	ErrImageTooBig Error = "decoding png: image is too big"

	// ErrCreatingPixmap is the error of DecodePNG when the decoded pixels do
	// not make a Pixmap. Upstream gives "failed to create a pixmap".
	ErrCreatingPixmap Error = "decoding png: creating a pixmap"

	// ErrCreatingMask is the error of DecodeMaskPNG when the decoded values do
	// not make a Mask. Upstream gives "failed to create a mask".
	ErrCreatingMask Error = "decoding png: creating a mask"
)

// roxmltree returns a *roxmltree.Error that wraps one of the
// following errors. Its message is "parsing xml: " and the Display text of
// upstream, with the position and the data of the case.

// The sentinel errors of roxmltree.
const (
	// ErrXMLInvalidXMLPrefixURI is Error::InvalidXmlPrefixUri of roxmltree.
	// The `xmlns:xml` attribute must have an
	// <http://www.w3.org/XML/1998/namespace> URI.
	ErrXMLInvalidXMLPrefixURI Error = "parsing xml: 'xml' namespace prefix mapped to wrong URI"

	// ErrXMLUnexpectedXMLURI is Error::UnexpectedXmlUri of roxmltree. Only
	// the `xmlns:xml` attribute can have the
	// <http://www.w3.org/XML/1998/namespace> URI.
	ErrXMLUnexpectedXMLURI Error = "parsing xml: the 'xml' namespace URI is used for not 'xml' prefix"

	// ErrXMLUnexpectedXMLNSURI is Error::UnexpectedXmlnsUri of roxmltree.
	// The <http://www.w3.org/2000/xmlns/> URI must not be declared.
	ErrXMLUnexpectedXMLNSURI Error = "parsing xml: the 'xmlns' URI is used, but it must not be declared"

	// ErrXMLInvalidElementNamePrefix is Error::InvalidElementNamePrefix of
	// roxmltree. `xmlns` can not be used as an element prefix.
	ErrXMLInvalidElementNamePrefix Error = "parsing xml: the 'xmlns' prefix is used, but it must not be"

	// ErrXMLDuplicatedNamespace is Error::DuplicatedNamespace of roxmltree.
	// A namespace was already defined on this element.
	ErrXMLDuplicatedNamespace Error = "parsing xml: namespace is already defined"

	// ErrXMLUnknownNamespace is Error::UnknownNamespace of roxmltree. An
	// element or an attribute has an unknown qualified name prefix.
	ErrXMLUnknownNamespace Error = "parsing xml: an unknown namespace prefix"

	// ErrXMLUnexpectedCloseTag is Error::UnexpectedCloseTag of roxmltree.
	// The tree structure is not correct.
	ErrXMLUnexpectedCloseTag Error = "parsing xml: unexpected close tag name"

	// ErrXMLUnexpectedEntityCloseTag is Error::UnexpectedEntityCloseTag of
	// roxmltree. An entity value starts with a close tag.
	ErrXMLUnexpectedEntityCloseTag Error = "parsing xml: unexpected close tag"

	// ErrXMLUnknownEntityReference is Error::UnknownEntityReference of
	// roxmltree. A reference names an entity that the DTD does not define.
	ErrXMLUnknownEntityReference Error = "parsing xml: unknown entity reference"

	// ErrXMLMalformedEntityReference is Error::MalformedEntityReference of
	// roxmltree. A `&` character inside an attribute value or text does not
	// start a correct reference.
	ErrXMLMalformedEntityReference Error = "parsing xml: malformed entity reference"

	// ErrXMLEntityReferenceLoop is Error::EntityReferenceLoop of roxmltree.
	// The depth limit of entities is 10, and an entity can expand 255
	// references at most.
	ErrXMLEntityReferenceLoop Error = "parsing xml: a possible entity reference loop is detected"

	// ErrXMLInvalidAttributeValue is Error::InvalidAttributeValue of
	// roxmltree. An attribute value cannot have a `<` character.
	ErrXMLInvalidAttributeValue Error = "parsing xml: unescaped '<' found"

	// ErrXMLDuplicatedAttribute is Error::DuplicatedAttribute of roxmltree.
	// An element has a duplicated attribute, after namespaces are resolved.
	ErrXMLDuplicatedAttribute Error = "parsing xml: attribute is already defined"

	// ErrXMLNoRootNode is Error::NoRootNode of roxmltree. The XML document
	// must have at least one element.
	ErrXMLNoRootNode Error = "parsing xml: the document does not have a root node"

	// ErrXMLUnclosedRootNode is Error::UnclosedRootNode of roxmltree. The
	// root node was opened but never closed.
	ErrXMLUnclosedRootNode Error = "parsing xml: the root node was opened but never closed"

	// ErrXMLUnexpectedDeclaration is Error::UnexpectedDeclaration of
	// roxmltree. An XML document can have only one XML declaration, at its
	// start.
	ErrXMLUnexpectedDeclaration Error = "parsing xml: unexpected XML declaration"

	// ErrXMLDTDDetected is Error::DtdDetected of roxmltree. The document has
	// a DTD and the option AllowDTD is false.
	ErrXMLDTDDetected Error = "parsing xml: XML with DTD detected"

	// ErrXMLNodesLimitReached is Error::NodesLimitReached of roxmltree. The
	// document has more nodes than the option NodesLimit allows, or its
	// elements nest deeper than math.MaxUint32 levels.
	ErrXMLNodesLimitReached Error = "parsing xml: nodes limit reached"

	// ErrXMLAttributesLimitReached is Error::AttributesLimitReached of
	// roxmltree. One element has more than math.MaxUint16 attributes, or the
	// document has math.MaxUint32 attributes.
	ErrXMLAttributesLimitReached Error = "parsing xml: too many attributes were parsed"

	// ErrXMLNamespacesLimitReached is Error::NamespacesLimitReached of
	// roxmltree. The document has too many namespaces.
	ErrXMLNamespacesLimitReached Error = "parsing xml: more than 2^16 unique namespaces were parsed"

	// ErrXMLInvalidName is Error::InvalidName of roxmltree.
	ErrXMLInvalidName Error = "parsing xml: invalid name token"

	// ErrXMLNonXMLChar is Error::NonXmlChar of roxmltree. The valid
	// characters are those of <https://www.w3.org/TR/xml/#char32>.
	ErrXMLNonXMLChar Error = "parsing xml: a non-XML character found"

	// ErrXMLInvalidChar is Error::InvalidChar of roxmltree. A byte is not
	// the one that was expected.
	ErrXMLInvalidChar Error = "parsing xml: unexpected character"

	// ErrXMLInvalidChar2 is Error::InvalidChar2 of roxmltree. A byte is not
	// of the kind that was expected.
	ErrXMLInvalidChar2 Error = "parsing xml: unexpected character kind"

	// ErrXMLInvalidString is Error::InvalidString of roxmltree. A string is
	// not the one that was expected.
	ErrXMLInvalidString Error = "parsing xml: unexpected string"

	// ErrXMLInvalidExternalID is Error::InvalidExternalID of roxmltree. The
	// DTD has an ExternalID that is not correct.
	ErrXMLInvalidExternalID Error = "parsing xml: invalid ExternalID"

	// ErrXMLEntityResolver is Error::EntityResolver of roxmltree. The entity
	// resolver returned an error.
	ErrXMLEntityResolver Error = "parsing xml: entity resolver failed"

	// ErrXMLInvalidComment is Error::InvalidComment of roxmltree. A comment
	// cannot contain `--` or end with `-`.
	ErrXMLInvalidComment Error = "parsing xml: comment contains '--'"

	// ErrXMLInvalidCharacterData is Error::InvalidCharacterData of
	// roxmltree. Character data cannot contain `]]>`.
	ErrXMLInvalidCharacterData Error = "parsing xml: ']]>' is not allowed inside a character data"

	// ErrXMLUnknownToken is Error::UnknownToken of roxmltree.
	ErrXMLUnknownToken Error = "parsing xml: unknown token" //nolint:gosec // G101: an error message, not a credential.

	// ErrXMLUnexpectedEndOfStream is Error::UnexpectedEndOfStream of
	// roxmltree. The stream ended earlier than expected.
	ErrXMLUnexpectedEndOfStream Error = "parsing xml: unexpected end of stream"

	// ErrXMLBuildOrder is the error of a roxmltree.Builder for a call out of
	// order, such as an attribute after the content of an element, a second
	// root element, text outside the root element, or a call after Document
	// (D58). Upstream has no Builder.
	ErrXMLBuildOrder Error = "building xml: call out of order"
)

// internal/simplecss wraps each of the following errors in an error whose text
// is the text of upstream, such as "invalid ident at 1:3", so that errors.Is
// finds the sentinel error.

// The sentinel errors of internal/simplecss.
const (
	// ErrCSSUnexpectedEndOfStream is Error::UnexpectedEndOfStream in
	// simplecss src/lib.rs. The stream ended earlier than the parser
	// expected. Upstream gives "unexpected end of stream".
	ErrCSSUnexpectedEndOfStream Error = "parsing css: unexpected end of stream"

	// ErrCSSInvalidIdent is Error::InvalidIdent in simplecss src/lib.rs.
	// Upstream gives "invalid ident at <row>:<col>".
	ErrCSSInvalidIdent Error = "parsing css: invalid ident"

	// ErrCSSInvalidComment is Error::InvalidComment in simplecss src/lib.rs,
	// for a comment that is not closed. Upstream gives "invalid comment at
	// <row>:<col>".
	ErrCSSInvalidComment Error = "parsing css: invalid comment"

	// ErrCSSInvalidValue is Error::InvalidValue in simplecss src/lib.rs, for
	// an invalid value of a declaration. Upstream gives "invalid value at
	// <row>:<col>".
	ErrCSSInvalidValue Error = "parsing css: invalid value"

	// ErrCSSInvalidByte is Error::InvalidByte in simplecss src/lib.rs.
	// Upstream gives "expected '<byte>' not '<byte>' at <row>:<col>".
	ErrCSSInvalidByte Error = "parsing css: invalid byte"

	// ErrCSSSelectorMissing is Error::SelectorMissing in simplecss
	// src/lib.rs. Upstream gives "selector missing".
	ErrCSSSelectorMissing Error = "parsing css: selector missing"

	// ErrCSSUnexpectedSelector is Error::UnexpectedSelector in simplecss
	// src/lib.rs. Upstream gives "unexpected selector".
	ErrCSSUnexpectedSelector Error = "parsing css: unexpected selector"

	// ErrCSSUnexpectedCombinator is Error::UnexpectedCombinator in simplecss
	// src/lib.rs. Upstream gives "unexpected combinator".
	ErrCSSUnexpectedCombinator Error = "parsing css: unexpected combinator"

	// ErrCSSInvalidAttributeSelector is Error::InvalidAttributeSelector in
	// simplecss src/lib.rs, for an invalid or unsupported attribute
	// selector. Upstream gives "invalid or unsupported attribute selector".
	ErrCSSInvalidAttributeSelector Error = "parsing css: invalid or unsupported attribute selector"

	// ErrCSSInvalidLanguagePseudoClass is Error::InvalidLanguagePseudoClass
	// in simplecss src/lib.rs. Upstream gives "invalid language
	// pseudo-class".
	ErrCSSInvalidLanguagePseudoClass Error = "parsing css: invalid language pseudo-class"
)

// Each message of the following errors is the Display text of svgtypes 0.16.1
// after the prefix "parsing svg value: ". An error with data, such as a
// position, wraps its sentinel error and adds the data, as upstream writes it.

// The sentinel errors of the enum Error in svgtypes src/error.rs.
const (
	// ErrSVGTypesUnexpectedEndOfStream is Error::UnexpectedEndOfStream in
	// svgtypes src/error.rs. An input data ended earlier than expected.
	ErrSVGTypesUnexpectedEndOfStream Error = "parsing svg value: unexpected end of stream"

	// ErrSVGTypesUnexpectedData is Error::UnexpectedData in svgtypes
	// src/error.rs. An input text contains unknown data. The error wraps it
	// with the position.
	ErrSVGTypesUnexpectedData Error = "parsing svg value: unexpected data"

	// ErrSVGTypesInvalidValue is Error::InvalidValue in svgtypes src/error.rs.
	// A provided string does not have a valid data.
	ErrSVGTypesInvalidValue Error = "parsing svg value: invalid value"

	// ErrSVGTypesInvalidIdent is Error::InvalidIdent in svgtypes src/error.rs.
	// An invalid CSS ident.
	ErrSVGTypesInvalidIdent Error = "parsing svg value: invalid ident"

	// ErrSVGTypesInvalidChar is Error::InvalidChar in svgtypes src/error.rs.
	// An invalid or unexpected character. The error wraps it with the actual
	// character, the expected characters and the position.
	ErrSVGTypesInvalidChar Error = "parsing svg value: invalid char"

	// ErrSVGTypesInvalidString is Error::InvalidString in svgtypes
	// src/error.rs. An unexpected string. The error wraps it with the actual
	// string, the expected strings and the position.
	ErrSVGTypesInvalidString Error = "parsing svg value: invalid string"

	// ErrSVGTypesInvalidNumber is Error::InvalidNumber in svgtypes
	// src/error.rs. An invalid number. The error wraps it with the position.
	ErrSVGTypesInvalidNumber Error = "parsing svg value: invalid number"
)

// The sentinel errors of the enum ViewBoxError in svgtypes src/viewbox.rs.
const (
	// ErrSVGTypesViewBoxInvalidNumber is ViewBoxError::InvalidNumber in
	// svgtypes src/viewbox.rs. One of the numbers is invalid.
	ErrSVGTypesViewBoxInvalidNumber Error = "parsing svg value: viewBox contains an invalid number"

	// ErrSVGTypesViewBoxInvalidSize is ViewBoxError::InvalidSize in svgtypes
	// src/viewbox.rs. The viewBox has a negative or zero size.
	ErrSVGTypesViewBoxInvalidSize Error = "parsing svg value: viewBox has a negative or zero size"
)

// The sentinel errors of the enum TransformOriginError in svgtypes
// src/transform_origin.rs.
const (
	// ErrSVGTypesTransformOriginMissingParameters is
	// TransformOriginError::MissingParameters in svgtypes
	// src/transform_origin.rs.
	ErrSVGTypesTransformOriginMissingParameters Error = "parsing svg value: transform origin doesn't have enough parameters"

	// ErrSVGTypesTransformOriginInvalidParameters is
	// TransformOriginError::InvalidParameters in svgtypes
	// src/transform_origin.rs. One of the parameters is invalid.
	ErrSVGTypesTransformOriginInvalidParameters Error = "parsing svg value: transform origin has invalid parameters"

	// ErrSVGTypesTransformOriginZIndexIsPercentage is
	// TransformOriginError::ZIndexIsPercentage in svgtypes
	// src/transform_origin.rs. The z offset is a percentage.
	ErrSVGTypesTransformOriginZIndexIsPercentage Error = "parsing svg value: z-index cannot be a percentage"
)

// The sentinel errors of the enum FilterValueListParserError in svgtypes
// src/filter_functions.rs. Each one wraps the position. The case
// StreamErrors holds an Error of src/error.rs, and okage returns that error
// as it is.
const (
	// ErrSVGTypesFilterPercentageValue is
	// FilterValueListParserError::PercentageValue in svgtypes
	// src/filter_functions.rs. A length has a percentage value.
	ErrSVGTypesFilterPercentageValue Error = "parsing svg value: a percentage value detected"

	// ErrSVGTypesFilterNegativeValue is
	// FilterValueListParserError::NegativeValue in svgtypes
	// src/filter_functions.rs. A value is negative.
	ErrSVGTypesFilterNegativeValue Error = "parsing svg value: a negative value detected"

	// ErrSVGTypesFilterInvalidAngle is
	// FilterValueListParserError::InvalidAngle in svgtypes
	// src/filter_functions.rs.
	ErrSVGTypesFilterInvalidAngle Error = "parsing svg value: an invalid angle"

	// ErrSVGTypesFilterMissingDropShadowOffset is
	// FilterValueListParserError::MissingDropShadowOffset in svgtypes
	// src/filter_functions.rs. The offset values of drop-shadow are not set.
	ErrSVGTypesFilterMissingDropShadowOffset Error = "parsing svg value: drop-shadow offset values are expected"

	// ErrSVGTypesFilterInvalidURL is FilterValueListParserError::InvalidUrl
	// in svgtypes src/filter_functions.rs. Usually an empty url.
	ErrSVGTypesFilterInvalidURL Error = "parsing svg value: an invalid url"
)

// Each message of the following errors is "parsing svg: " and the Display
// text of usvg 0.49.0. ErrSVGParsingFailed wraps the error of
// roxmltree.

// The sentinel errors of the enum Error in usvg src/parser/mod.rs. The case
// SvgzFeatureNotEnabled has no port, because okage always reads SVGZ data.
const (
	// ErrSVGNotAnUTF8Str is Error::NotAnUtf8Str in usvg src/parser/mod.rs.
	// Only UTF-8 content are supported.
	ErrSVGNotAnUTF8Str Error = "parsing svg: provided data has not an UTF-8 encoding"

	// ErrSVGMalformedGZip is Error::MalformedGZip in usvg
	// src/parser/mod.rs. Compressed SVG must use the GZip algorithm.
	ErrSVGMalformedGZip Error = "parsing svg: provided data has a malformed GZip content"

	// ErrSVGSvgzDecompressionLimitReached is
	// Error::SvgzDecompressionLimitReached in usvg src/parser/mod.rs. usvg
	// does not allow SVGZ data that decompresses to more than 1 GiB for
	// security reasons.
	ErrSVGSvgzDecompressionLimitReached Error = "parsing svg: the maximum decompressed SVGZ size has been reached"

	// ErrSVGElementsLimitReached is Error::ElementsLimitReached in usvg
	// src/parser/mod.rs. usvg does not allow SVG with more than 1_000_000
	// elements for security reasons.
	ErrSVGElementsLimitReached Error = "parsing svg: the maximum number of SVG elements has been reached"

	// ErrSVGInvalidSize is Error::InvalidSize in usvg src/parser/mod.rs. SVG
	// does not have a valid size. It occurs when width and/or height are
	// <= 0, and also if width, height and viewBox are not set.
	ErrSVGInvalidSize Error = "parsing svg: SVG has an invalid size"

	// ErrSVGParsingFailed is Error::ParsingFailed in usvg
	// src/parser/mod.rs. It failed to parse an SVG data. The error wraps
	// the error of roxmltree. Upstream gives "SVG data parsing
	// failed cause " and the error of roxmltree.
	ErrSVGParsingFailed Error = "parsing svg: SVG data parsing failed"
)

// The sentinel errors of the Renderer of svg (D36). They take the place of
// the errors of github.com/xo/resvg for an invalid size or scale.
const (
	// ErrSVGInvalidRenderSize is the error of a render whose image has no
	// pixel, or more pixels than a pixmap can hold.
	ErrSVGInvalidRenderSize Error = "rendering svg: invalid width or height"

	// ErrSVGInvalidRenderScale is the error of a render whose scale is zero
	// on an axis.
	ErrSVGInvalidRenderScale Error = "rendering svg: invalid scale"
)

// The sentinel errors of ShapeText of svg (D37).
const (
	// ErrSVGTextInvalidSize is the error of ShapeText when the font size is
	// not larger than 0.
	ErrSVGTextInvalidSize Error = "shaping text: invalid font size"

	// ErrSVGTextNoFont is the error of ShapeText when no font of the
	// database draws the text.
	ErrSVGTextNoFont Error = "shaping text: no font draws the text"
)

// The sentinel errors of html.
const (
	// ErrHTMLSyntax is the error of html.Parse for a label that is not valid
	// XML, or that breaks the grammar of the HTML-like labels of Graphviz.
	// html returns an *html.SyntaxError that wraps it, with the position in
	// the label.
	ErrHTMLSyntax Error = "parsing html: syntax error"

	// ErrHTMLMeasure is the error of html.Label.Layout when the measure of
	// text returns an error. html wraps that error with this one.
	ErrHTMLMeasure Error = "laying out html: measuring text"
)

// The sentinel errors of lottie (D41).
const (
	// ErrLottieParse is the error of lottie.Parse for data that is not a
	// Lottie file that velato reads. lottie wraps the error of the JSON
	// decoder with this one.
	ErrLottieParse Error = "parsing lottie"

	// ErrLottieInvalid is the error of lottie.Parse for a file with an
	// invalid value, such as a frame rate that is not finite and positive.
	ErrLottieInvalid Error = "parsing lottie: invalid value"

	// ErrLottieUnsupported is the error of lottie.Parse for a file with a
	// feature that velato does not support, where velato panics.
	ErrLottieUnsupported Error = "parsing lottie: unsupported feature"

	// ErrLottieEvaluation is the error of the evaluation of a frame for a
	// file whose layers cannot be evaluated, such as a cycle of parents or
	// a missing asset. lottie returns an *lottie.EvaluationError that wraps
	// it.
	ErrLottieEvaluation Error = "evaluating lottie"

	// ErrLottieEmpty is the error of the helpers of lottie that draw or time
	// a composition for a composition with no size, no frames or no frame
	// rate, and for a target size that is not positive (D44).
	ErrLottieEmpty Error = "lottie: no size or no frames"

	// ErrLottieDotLottie is the error of lottie.OpenDotLottie for data that
	// is not a dotLottie archive, or an archive with no animation (D44).
	ErrLottieDotLottie Error = "reading dotlottie"
)

// The sentinel errors of texmath (D78). An error of texmath.Parse is a
// *texmath.SyntaxError that wraps one of them.
const (
	// ErrTeXMathSyntax is the error of texmath.Parse for TeX math that the
	// parser cannot read, such as a missing }, a \left without a \right, or
	// \begin{x} closed by \end{y}. The *texmath.SyntaxError gives the
	// position and the message of go-tex/math.
	ErrTeXMathSyntax Error = "parsing tex math"

	// ErrTeXMathUnknownCommand is the error of texmath.Parse for an unknown
	// command or environment. The *texmath.SyntaxError also wraps
	// ErrTeXMathSyntax, and its field Command names the command.
	ErrTeXMathUnknownCommand Error = "parsing tex math: unknown command"

	// ErrMathLimit is the error of texmath for a formula past one of its
	// limits, such as the depth of nesting, the number of nodes, or the
	// number of tokens after the expansion of the macros. go-tex/math has no
	// such limit.
	ErrMathLimit Error = "typesetting math: limit reached"

	// ErrMathNoMathTable is the error of the layout of texmath for a face
	// without a MATH table, as New of go-tex/math gives.
	ErrMathNoMathTable Error = "laying out math: the face has no MATH table"
)

// The sentinel errors of the conversion of fonts in a web format (D45, D51).
const (
	// ErrFontData is the error of webfont.Convert and svg.ConvertFontData
	// for a font in WOFF, WOFF2 or EOT whose data is malformed. The
	// conversion wraps a more precise error with this one.
	ErrFontData Error = "converting font data"

	// ErrFontUnsupported is the error of webfont.Convert and
	// svg.ConvertFontData for data that is not a font of a known format, and
	// for an EOT file that uses MicroType Express compression.
	ErrFontUnsupported Error = "converting font data: unsupported format"
)

// The sentinel errors of the font subsets of the PDF writer, one for each case
// of the enum Error of subsetter (D62), and one for the limit of D74. The text
// after "subsetting font: " is the Display text of upstream.
const (
	// ErrSubsetUnknownKind is Error::UnknownKind of subsetter. The file
	// contains an unknown kind of font.
	ErrSubsetUnknownKind Error = "subsetting font: unknown font kind"

	// ErrSubsetMalformedFont is Error::MalformedFont of subsetter. The font
	// is malformed, or the code that reads the font has a fault.
	ErrSubsetMalformedFont Error = "subsetting font: malformed font"

	// ErrSubsetUnimplemented is Error::Unimplemented of subsetter. The font
	// relies on a feature that the subsetter does not implement, so the
	// subset cannot be made.
	ErrSubsetUnimplemented Error = "subsetting font: unsupported feature in font"

	// ErrSubsetFailed is Error::SubsetError of subsetter. An unexpected error
	// occurred when the subsetter made the subset. It shows a fault in the
	// logic of the subsetter.
	ErrSubsetFailed Error = "subsetting font: subsetting of font failed"

	// ErrSubsetOverflow is Error::OverflowError of subsetter. A value
	// overflowed during the computation. The font or the logic of the
	// subsetter can cause it.
	ErrSubsetOverflow Error = "subsetting font: overflow occurred"

	// ErrSubsetCFF is Error::CFFError of subsetter. An error occurred while
	// the subsetter processed the CFF table.
	ErrSubsetCFF Error = "subsetting font: processing CFF table failed"

	// ErrSubsetTooLarge is not in subsetter. The data of the glyphs of the
	// subset is larger than 8 times the size of the font data plus 1 MiB.
	// A hostile font can point many glyph IDs at one large glyph, and
	// subsetter copies that glyph for each ID (D74).
	ErrSubsetTooLarge Error = "subsetting font: subset is too large"
)

// The sentinel errors of cssselect2 (D50).
const (
	// ErrCSSSelector is SelectorError of cssselect2, for a selector that is
	// invalid or that cssselect2 does not support. cssselect2 returns a
	// *cssselect2.SelectorError that wraps it, with the message of upstream.
	ErrCSSSelector Error = "parsing css selector"
)

// The sentinel errors of the PDF writer of pdf, for the cases of KrillaError
// and of LimitError of krilla src/error.rs that the base port keeps, and for
// the panics of krilla that a caller can cause (D62). The text after
// "writing pdf: " is the Display text of upstream, where upstream has one.
const (
	// ErrPDFValidation is KrillaError::Validation of krilla. The validator
	// of pdf.WithArchivalValidator found faults in the document (D99). The
	// error gives the number of faults.
	ErrPDFValidation Error = "writing pdf: validation failed"

	// ErrPDFXMP is KrillaError::Xmp of krilla. The custom XMP metadata of
	// the document is not valid (D99). Document.Finish returns a
	// *pdf.XMPError that wraps it, with the case of XmpError and its name.
	ErrPDFXMP Error = "writing pdf: invalid custom XMP metadata"

	// ErrPDFTooLargeFloat is KrillaError::Limit with LimitError::TooLargeFloat
	// of krilla. A float is larger than PDF 1.4 allows.
	ErrPDFTooLargeFloat Error = "writing pdf: PDF version limit exceeded: a float exceeded the maximum allowed size"

	// ErrPDFTooLongArray is KrillaError::Limit with LimitError::TooLongArray
	// of krilla. An array is longer than PDF 1.4 allows.
	ErrPDFTooLongArray Error = "writing pdf: PDF version limit exceeded: an array exceeded the maximum allowed length"

	// ErrPDFTooLongDictionary is KrillaError::Limit with
	// LimitError::TooLongDictionary of krilla. A dictionary has more entries
	// than PDF 1.4 allows.
	ErrPDFTooLongDictionary Error = "writing pdf: PDF version limit exceeded: a dictionary exceeded the maximum allowed number of entries"

	// ErrPDFImage is KrillaError::Image of krilla, and the error of a
	// function of pdf that makes an image from data that it cannot read. An
	// image could not be read or decoded. The error that wraps it holds the
	// message of the decoder.
	ErrPDFImage Error = "writing pdf: failed to process image"

	// ErrPDFSixteenBitImage is KrillaError::SixteenBitImage of krilla. A
	// document of PDF 1.4 holds an image with 16 bits for each component.
	ErrPDFSixteenBitImage Error = "writing pdf: sixteen bit images require PDF 1.5 or newer, but the selected PDF version does not support them"

	// ErrPDFVersion is ConfigurationError::VersionDoesNotMatchValidatorsRange
	// of krilla src/configure/mod.rs. The option WithPDFVersion gave a
	// version that pdf does not know. Document.Finish returns it.
	ErrPDFVersion Error = "writing pdf: the PDF version does not match the range of the validators"

	// ErrPDFInvalidBox is the error of Document.Finish for a box of a page
	// that becomes invalid when the page is flipped into the coordinates of
	// PDF, such as a box with a coordinate near the largest float32. krilla
	// panics in this case.
	ErrPDFInvalidBox Error = "writing pdf: a box of a page is not valid"

	// ErrPDFFinished is the error of a second call of Document.Finish.
	// krilla consumes the document when it finishes it.
	ErrPDFFinished Error = "writing pdf: the document is already finished"

	// ErrPDFPushPop is the error of Document.Finish for a surface whose
	// pushes and pops do not match: a pop without a push, or a push without
	// a pop when the surface finishes. krilla panics in this case.
	ErrPDFPushPop Error = "writing pdf: the pushes and the pops of a surface do not match"

	// ErrPDFInvalidClipPath is the error of Document.Finish for a clip path
	// that becomes invalid in the coordinates of PDF, such as a path with a
	// coordinate near the largest float32 under a transform that scales it
	// up. krilla panics in this case.
	ErrPDFInvalidClipPath Error = "writing pdf: a clip path is not valid in the coordinates of the page"

	// ErrPDFInvalidStroke is the error of Document.Finish for a stroke whose
	// width is negative or NaN. krilla panics in this case.
	ErrPDFInvalidStroke Error = "writing pdf: the width of a stroke is not valid"

	// ErrPDFInvalidPath is the error of Document.Finish for a path to stroke
	// with a point that is NaN, or with a coordinate whose magnitude, with
	// the width of the stroke, is above 2^60. When krilla computes the bbox
	// of the stroke, its stroker can panic for such a path, or not end (D66).
	ErrPDFInvalidPath Error = "writing pdf: a path to stroke has coordinates that are not valid"

	// ErrPDFMixedColorSpaces is the error of Document.Finish for a gradient
	// whose stops have colors in color spaces with different numbers of
	// components, such as RGB and CMYK. krilla panics in this case (D66).
	ErrPDFMixedColorSpaces Error = "writing pdf: the stops of a gradient are in different color spaces"

	// ErrPDFInvalidGradient is the error of Document.Finish for a gradient
	// with a transform that cannot be inverted where the gradient needs the
	// inverse. krilla panics in this case.
	ErrPDFInvalidGradient Error = "writing pdf: a gradient is not valid"

	// ErrPDFDuplicateNamedDestination is
	// KrillaError::DuplicateNamedDestination of krilla. The same name of a
	// destination has two different destinations. The error names the
	// destination.
	ErrPDFDuplicateNamedDestination Error = "writing pdf: duplicate named destination"

	// ErrPDFInvalidDestination is the error of Document.Finish for a
	// destination that links to a page that does not exist. krilla panics in
	// this case.
	ErrPDFInvalidDestination Error = "writing pdf: a destination links to a page that does not exist"

	// ErrPDFInvalidAnnotation is the error of Document.Finish for a link
	// annotation with no target, with quadrilaterals that give no
	// rectangle, or with a rectangle that is not valid in the coordinates of
	// the page. krilla panics in these cases.
	ErrPDFInvalidAnnotation Error = "writing pdf: a link annotation is not valid"

	// ErrPDFFont is KrillaError::Font of krilla. Document.Finish cannot
	// embed a font, for example because the subset of the font fails. The
	// error names the font, when the font has a PostScript name, and gives
	// the message of upstream.
	ErrPDFFont Error = "writing pdf: failed to embed font"

	// ErrPDFInvalidFont is the error of NewFont for data that is not a
	// TrueType or OpenType font, or for an index that the data does not
	// have. krilla returns None in these cases.
	ErrPDFInvalidFont Error = "writing pdf: the font cannot be read"

	// ErrPDFInvalidGlyph is the error of Document.Finish for a glyph of
	// Surface.DrawGlyphs whose range is not a range of the text, or whose
	// ID is above 65535. krilla panics in these cases.
	ErrPDFInvalidGlyph Error = "writing pdf: a glyph is not valid"
)
