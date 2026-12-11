package xmlreader

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

type RateItem struct {
	NumCode  int     `json:"num_code"  xml:"NumCode"`
	CharCode string  `json:"char_code" xml:"CharCode"`
	Value    float64 `json:"value"     xml:"-"`
}

func (item *RateItem) UnmarshalXML(dec *xml.Decoder, elem xml.StartElement) error {
	var raw struct {
		NumCode  int    `xml:"NumCode"`
		CharCode string `xml:"CharCode"`
		RawRate  string `xml:"Value"`
	}

	if decodeErr := dec.DecodeElement(&raw, &elem); decodeErr != nil {
		return fmt.Errorf("failed to decode Valute element: %w", decodeErr)
	}

	normalized := strings.Replace(raw.RawRate, ",", ".", 1)

	parsedRate, parseErr := strconv.ParseFloat(normalized, 64)
	if parseErr != nil {
		return fmt.Errorf("failed to parse Valute value %q: %w", raw.RawRate, parseErr)
	}

	item.NumCode = raw.NumCode
	item.CharCode = raw.CharCode
	item.Value = parsedRate

	return nil
}

type ExchangeRates struct {
	Name  string     `xml:"name,attr"`
	Date  string     `xml:"Date,attr"`
	Items []RateItem `xml:"Valute"`
}

func ReadRatesXML(filePath string) ExchangeRates {
	xmlFile, openErr := os.Open(filePath)
	if openErr != nil {
		panic(fmt.Sprintln("xml file is uncorrect " + openErr.Error()))
	}

	defer func() {
		if closeErr := xmlFile.Close(); closeErr != nil {
			panic(closeErr)
		}
	}()

	xmlDec := xml.NewDecoder(xmlFile)
	xmlDec.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) {
		return transform.NewReader(r, charmap.Windows1251.NewDecoder()), nil
	}

	var rates ExchangeRates

	if decodeErr := xmlDec.Decode(&rates); decodeErr != nil {
		panic(fmt.Sprintln("The structure of xml file is wrong" + decodeErr.Error()))
	}

	return rates
}

func SortRatesDesc(rates *ExchangeRates) {
	slices.SortFunc(rates.Items, func(first, second RateItem) int {
		return cmp.Compare(second.Value, first.Value)
	})
}
