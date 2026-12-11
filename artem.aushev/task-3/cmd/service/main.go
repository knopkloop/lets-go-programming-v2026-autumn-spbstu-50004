package main

import (
	"task-3/internal/appcfg"
	"task-3/internal/jsonwriter"
	"task-3/internal/xmlreader"
)

func main() {
	settings, cfgErr := appcfg.LoadSettings()
	if cfgErr != nil {
		panic("Failed to parse config: " + cfgErr.Error())
	}

	parsedRates := xmlreader.ReadRatesXML(settings.InputFile)
	xmlreader.SortRatesDesc(&parsedRates)
	jsonwriter.SaveRatesJSON(parsedRates.Items, settings.OutputFile)
}
