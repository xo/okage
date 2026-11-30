package lottie

// This file ports nothing. It holds the lenient decoder of D110, which reads a
// Lottie file that does not follow the schema exactly.

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	"encoding/json/v2"
)

// errUnknownValue is the error of an UnmarshalJSON method for a value that
// its enumeration does not have. An optional field with such a value is
// absent, so the default of the field applies (D110).
var errUnknownValue = errors.New("unknown value")

// decodeOptions are the options of decode: the behavior of encoding/json,
// with the lenient unmarshalers of D110.
var decodeOptions = json.JoinOptions(
	jsonv1.DefaultOptionsV1(),
	json.WithUnmarshalers(json.JoinUnmarshalers(
		signedNumber[int](math.MinInt, math.MaxInt),
		signedNumber[int8](math.MinInt8, math.MaxInt8),
		signedNumber[int16](math.MinInt16, math.MaxInt16),
		signedNumber[int32](math.MinInt32, math.MaxInt32),
		signedNumber[int64](math.MinInt64, math.MaxInt64),
		unsignedNumber[uint](math.MaxUint),
		unsignedNumber[uint8](math.MaxUint8),
		unsignedNumber[uint16](math.MaxUint16),
		unsignedNumber[uint32](math.MaxUint32),
		unsignedNumber[uint64](math.MaxUint64),
		floatNumber[float32](),
		floatNumber[float64](),
		json.UnmarshalFromFunc(decodeBool),
		json.UnmarshalFromFunc(decodeString),
		optionalEnum[BlendModeSchema](),
		optionalEnum[Composite](),
		optionalEnum[FillRule](),
		optionalEnum[GradientType](),
		optionalEnum[LineCap](),
		optionalEnum[LineJoin](),
		optionalEnum[MaskMode](),
		optionalEnum[MatteMode](),
		optionalEnum[MergeMode](),
		optionalEnum[ShapeDirection](),
		optionalEnum[StrokeDashType](),
		optionalEnum[TrimMultipleShapes](),
	)),
)

// decode reads the JSON value data into v, as json.Unmarshal of
// encoding/json does, with the lenient conversions of D110:
//
//   - An integer field takes a number with a fraction, a boolean, or a
//     string that holds a number. A fraction is cut off, and a value out of
//     the range of the field takes the nearest end of the range.
//   - A float field takes a boolean or a string that holds a number.
//   - A boolean field takes a number, which is true when it is not 0, or a
//     string that strconv.ParseBool reads.
//   - A string field takes a number or a boolean, as its JSON text.
//   - An optional field of an enumeration, such as a blend mode, is absent
//     when its value is not one of the enumeration.
func decode(data []byte, v any) error {
	return json.Unmarshal(data, v, decodeOptions)
}

// readNumber reads a number, a boolean, or a string that holds a finite
// number from dec. ok is false, and dec is unchanged, for another kind of
// value.
func readNumber(dec *jsontext.Decoder) (f float64, ok bool, err error) {
	switch dec.PeekKind() {
	case '0', 't', 'f', '"':
	default:
		return 0, false, nil
	}
	tok, err := dec.ReadToken()
	if err != nil {
		return 0, true, err
	}
	switch tok.Kind() {
	case '0':
		f, err = tok.Float()
		return f, true, err
	case 't':
		return 1, true, nil
	case 'f':
		return 0, true, nil
	}
	s := strings.TrimSpace(tok.String())
	f, err = strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, true, fmt.Errorf("invalid number: %q", s)
	}
	return f, true, nil
}

// signedNumber is the lenient unmarshaler of a signed integer of the range
// lo to hi.
func signedNumber[T ~int | ~int8 | ~int16 | ~int32 | ~int64](lo, hi int64) *json.Unmarshalers {
	return json.UnmarshalFromFunc(func(dec *jsontext.Decoder, v *T) error {
		f, ok, err := readNumber(dec)
		switch {
		case !ok:
			return errors.ErrUnsupported
		case err != nil:
			return err
		case f <= float64(lo):
			*v = T(lo)
		case f >= float64(hi):
			*v = T(hi)
		default:
			*v = T(f)
		}
		return nil
	})
}

// unsignedNumber is the lenient unmarshaler of an unsigned integer of the
// range 0 to hi.
func unsignedNumber[T ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64](hi uint64) *json.Unmarshalers {
	return json.UnmarshalFromFunc(func(dec *jsontext.Decoder, v *T) error {
		f, ok, err := readNumber(dec)
		switch {
		case !ok:
			return errors.ErrUnsupported
		case err != nil:
			return err
		case f <= 0:
			*v = 0
		case f >= float64(hi):
			*v = T(hi)
		default:
			*v = T(f)
		}
		return nil
	})
}

// floatNumber is the lenient unmarshaler of a float. A JSON number goes to
// the default unmarshaler.
func floatNumber[T ~float32 | ~float64]() *json.Unmarshalers {
	return json.UnmarshalFromFunc(func(dec *jsontext.Decoder, v *T) error {
		if dec.PeekKind() == '0' {
			return errors.ErrUnsupported
		}
		f, ok, err := readNumber(dec)
		switch {
		case !ok:
			return errors.ErrUnsupported
		case err != nil:
			return err
		}
		*v = T(f)
		return nil
	})
}

// decodeBool is the lenient unmarshaler of a boolean.
func decodeBool(dec *jsontext.Decoder, v *bool) error {
	switch dec.PeekKind() {
	case '0':
		tok, err := dec.ReadToken()
		if err != nil {
			return err
		}
		f, err := tok.Float()
		*v = f != 0
		return err
	case '"':
		tok, err := dec.ReadToken()
		if err != nil {
			return err
		}
		s := strings.TrimSpace(tok.String())
		b, err := strconv.ParseBool(s)
		if err != nil {
			return fmt.Errorf("invalid boolean: %q", s)
		}
		*v = b
		return nil
	}
	return errors.ErrUnsupported
}

// decodeString is the lenient unmarshaler of a string.
func decodeString(dec *jsontext.Decoder, v *string) error {
	switch dec.PeekKind() {
	case '0', 't', 'f':
		raw, err := dec.ReadValue()
		if err != nil {
			return err
		}
		*v = string(raw)
		return nil
	}
	return errors.ErrUnsupported
}

// optionalEnum is the unmarshaler of an optional field of the enumeration T.
// The field is nil when the UnmarshalJSON method of T returns
// errUnknownValue.
func optionalEnum[T any, P interface {
	*T
	UnmarshalJSON(data []byte) error
}]() *json.Unmarshalers {
	return json.UnmarshalFromFunc(func(dec *jsontext.Decoder, pp **T) error {
		if dec.PeekKind() == 'n' {
			return errors.ErrUnsupported
		}
		raw, err := dec.ReadValue()
		if err != nil {
			return err
		}
		v := new(T)
		switch err := P(v).UnmarshalJSON(raw); {
		case errors.Is(err, errUnknownValue):
			*pp = nil
		case err != nil:
			return err
		default:
			*pp = v
		}
		return nil
	})
}
