// Command docvariants derives GOX alternatives for the website's Go examples.
// It reads source strings as a JSON array and prints the changed snippets
// keyed by their original source.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := variants(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "docvariants:", err)
		os.Exit(1)
	}
}

func variants(in io.Reader, out io.Writer) error {
	var sources []string
	if err := json.NewDecoder(in).Decode(&sources); err != nil {
		return err
	}
	result := make(map[string]string)
	for _, source := range sources {
		if variant := toGOX(source); variant != source {
			result[source] = variant
		}
	}
	return json.NewEncoder(out).Encode(result)
}
