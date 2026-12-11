package valute

import (
	"encoding/xml"
	"errors"
	"strconv"
	"strings"
)

var (
	ErrParseToFloat = errors.New("failed to parse float value")
	ErrDecode       = errors.New("failed to decode value")
)

type Valute struct {
	NumCode  int         `json:"num_code"  xml:"NumCode"`
	CharCode string      `json:"char_code" xml:"CharCode"`
	Value    CustomFloat `json:"value"     xml:"Value"`
}

type CustomFloat float64

func (f *CustomFloat) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var value string
	if err := d.DecodeElement(&value, &start); err != nil {
		return ErrDecode
	}

	value = strings.ReplaceAll(value, ",", ".")

	result, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return ErrParseToFloat
	}

	*f = CustomFloat(result)

	return nil
}
