package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/SazedWorldbringer/wcgo/internal/wc"
)

type metadata struct {
	bytes int
	lines int
	words int
}

func newMetadata() *metadata {
	return &metadata{}
}

func (m *metadata) populate(bytes []byte) {
	byteCount := wc.CountBytes(bytes)
	lineCount := wc.CountLines(bytes)
	wordCount := wc.CountWords(bytes)

	m.bytes += byteCount
	m.lines += lineCount
	m.words += wordCount
}

func populateMetadataFromReader(reader bufio.Reader, fileMetadata *metadata) {
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		fileMetadata.populate(line)
	}
}

func main() {
	var fileName string

	fileMetadata := newMetadata()

	bytesFlag := flag.Bool("c", false, "Count the bytes in file/stdin")
	linesFlag := flag.Bool("l", false, "Count the bytes in file/stdin")
	wordsFlag := flag.Bool("w", false, "Count the words in file/stdin")
	flag.Parse()

	args := flag.Args()

	if len(args) > 0 {
		fileName = args[0]
		file, err := os.Open(fileName)
		if err != nil {
			fmt.Println("error: ", err)
			os.Exit(1)
		}
		defer file.Close()

		reader := bufio.NewReader(file)
		populateMetadataFromReader(*reader, fileMetadata)
	} else {
		reader := bufio.NewReader(os.Stdin)
		populateMetadataFromReader(*reader, fileMetadata)
	}

	if *bytesFlag {
		fmt.Println(fileMetadata.bytes, fileName)
	}

	if *linesFlag {
		fmt.Println(fileMetadata.lines, fileName)
	}

	if *wordsFlag {
		fmt.Println(fileMetadata.words, fileName)
	}

	if !*bytesFlag && !*linesFlag && !*wordsFlag {
		fmt.Println(fileMetadata.lines, fileMetadata.words, fileMetadata.bytes, fileName)
	}
}
