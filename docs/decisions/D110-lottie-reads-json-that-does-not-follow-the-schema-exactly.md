# D110. `lottie` reads JSON that does not follow the schema exactly

Status: Decided, amends D41.

velato reads a Lottie file with serde, and serde takes only the types of the
schema. Many writers of Lottie files do not follow the schema exactly. For
example, the `json` module of Python writes a width of 200 as `200.0`, and
velato gives an error for it, because the width is an integer. A maintainer
found a file of this kind, and `lottie.Parse` gave an error for it. ThorVG reads
every number as a double and converts it, so ThorVG draws such a file.

The maintainers want `lottie` to read such files. D43 already makes `lottie`
draw as ThorVG where velato differs, so `lottie` reads as ThorVG reads too.

## Decision

1. `lottie` decodes JSON with `encoding/json/v2` of Go 1.27, with the options
   of `encoding/json` and a set of lenient unmarshalers. The package function
   `decode` in `lottie/okage_json.go` holds them. Each `UnmarshalJSON` method
   of the schema calls `decode` in place of `json.Unmarshal`, so the
   unmarshalers apply at each depth of the file. TinyGo builds and runs
   `encoding/json/v2`. D41 already allows `encoding/json` in `lottie`, and
   this decision extends that to `encoding/json/v2`.
2. The unmarshalers convert these values:
   - An integer field takes a number with a fraction, a boolean, or a string
     that holds a number. The fraction is cut off, as a cast in C++ does. A
     value outside the range of the field takes the nearest end of the range.
   - A float field takes a boolean or a string that holds a number.
   - A boolean field takes a number, which is true when it is not 0, or a
     string that `strconv.ParseBool` reads.
   - A string field takes a number or a boolean, as its JSON text.
   - A `BoolInt` is true for any value that is not 0, where velato takes only
     0 and 1.
   - A string that holds NaN or an infinity is an error. A value of another
     kind, such as an array in place of a number, is still an error.
3. An optional field of an enumeration, such as a blend mode or a line cap,
   is absent when its value is not one of the enumeration. The conversion
   then uses the default of the field. The star type, which is not optional,
   is a star for an unknown value.
4. A layer of a type that velato does not know, such as a camera or an audio
   layer, or a layer with no type, is a null layer. Its keys are not
   required, and its position is 0, 0 when it has none. A child of such a
   layer keeps its parent, as in ThorVG.
5. A shape item of a type that velato does not know, or with no type, is
   skipped, as in ThorVG.
6. The keys that velato requires for a known layer or shape item are still
   required. A file with a missing key is still an error.

## Consequences

A file that velato reads gives the same `Animation` as before, so the
comparisons with velato and ThorVG do not change. A file that velato does not
read can now give a composition. The tests in `lottie/okage_json_test.go`
cover each conversion.
