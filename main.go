package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"sort"
)

type BiomartQuery struct {
	client   *http.Client
	endpoint string
}

func toInt(s string) int {
	var i int
	_, err := fmt.Sscanf(s, "%d", &i)
	if err != nil {
		// return max
		return 1<<31 - 1

	}
	return i
}

// sort sorts a slice of slices of strings by the first element and then the second element
func sortrecs(records [][]string) {
	sort.Slice(records, func(i, j int) bool {

		first2 := toInt(records[i][1])
		second2 := toInt(records[j][1])
		if records[i][0] == records[j][0] {
			return first2 < second2
		}

		return records[i][0] < records[j][0]
	})

}

func (b *BiomartQuery) PerformQuery(biomartXML *os.File) {
	fmt.Println("Performing biomart query")

	biomartXMLFileBytes, err := io.ReadAll(biomartXML)
	if err != nil {
		fmt.Println("Error: could not read biomart xml file")
		os.Exit(1)
	}

	url := url.URL{
		Scheme: "http",
		Host:   "www.ensembl.org",
		Path:   "biomart/martservice",
	}

	query := url.Query()
	query.Set("query", string(biomartXMLFileBytes))
	url.RawQuery = query.Encode()

	log.Println(url.String())
	// create the request
	req, err := http.NewRequest("GET", url.String(), nil)
	if err != nil {
		fmt.Println("Error: could not create request")
		os.Exit(1)
	}

	req.Header.Set("Content-Type", "application/xml")

	// perform the request
	resp, err := b.client.Do(req)
	if err != nil {
		fmt.Println("Error: could not perform request")
		os.Exit(1)
	}

	// create csv scanner
	csvScanner := csv.NewReader(resp.Body)
	csvScanner.Comma = '\t'

	defer resp.Body.Close()
	// create csv writer

	var records [][]string
	for {
		record, err := csvScanner.Read()
		if err == io.EOF {
			break
		}

		if err != nil {
			fmt.Println("Error: could not read csv record")
			os.Exit(1)
		}

		chrom := record[0]
		start := record[1]
		end := record[2]

		strand := record[3]

		strandString := "+"
		if strand == "-1" {
			strandString = "-"
		}

		geneID := record[4]
		score := "0"

		records = append(records, []string{chrom, start, end, geneID, score, strandString})

	}

	sortrecs(records)

	// write output
	outputFile, err := os.Create("output.bed")
	if err != nil {
		fmt.Println("Error: could not create output file")
		os.Exit(1)
	}

	bufferedWriter := bufio.NewWriter(outputFile)

	csvWriter := csv.NewWriter(bufferedWriter)
	csvWriter.Comma = '\t'
	defer csvWriter.Flush()

	for _, record := range records {
		csvWriter.Write(record)
	}

	csvWriter.Flush()
}

func NewBiomartQuery(client *http.Client, endpoint string) *BiomartQuery {
	return &BiomartQuery{
		client:   client,
		endpoint: endpoint,
	}
}

func main() {

	httpClient := &http.Client{}

	// the first command line argument is the path to the biomart xml file
	biomartXMLPath := flag.String("biomartXMLPath", "", "Path to the biomart xml file")
	flag.Parse()

	if *biomartXMLPath == "" {
		fmt.Println("Error: biomartXMLPath is required")
		os.Exit(1)
	}

	// read the file
	biomartXML, err := os.Open(*biomartXMLPath)
	if err != nil {
		fmt.Println("Error: could not open biomart xml file")
		os.Exit(1)
	}

	// perform the biomart query
	biomartQuery := NewBiomartQuery(httpClient, "http://www.ensembl.org/biomart/martservice")
	biomartQuery.PerformQuery(biomartXML)

}
