package output

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"text/tabwriter"

	"gopkg.in/yaml.v3"
)

func Print(w io.Writer, data any, format string) error {
	switch format {
	case "json":
		return PrintJSON(w, data)
	case "yaml":
		return PrintYAML(w, data)
	case "table":
		return PrintTable(w, data)
	default:
		return fmt.Errorf("unsupported output format: %s", format)
	}
}

func PrintJSON(w io.Writer, data any) error {
	v, err := normalize(data)
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(b))
	return err
}

func PrintYAML(w io.Writer, data any) error {
	v, err := normalize(data)
	if err != nil {
		return err
	}
	b, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	_, err = w.Write(b)
	return err
}

func PrintTable(w io.Writer, data any) error {
	v, err := normalize(data)
	if err != nil {
		return err
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	switch value := v.(type) {
	case []any:
		for i, item := range value {
			if i > 0 {
				_, _ = fmt.Fprintln(tw)
			}
			printRecord(tw, item)
		}
	default:
		printRecord(tw, value)
	}
	return tw.Flush()
}

func normalize(data any) (any, error) {
	if raw, ok := data.(json.RawMessage); ok {
		if len(raw) == 0 || string(raw) == "null" {
			return nil, nil
		}
		var v any
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		return v, nil
	}
	return data, nil
}

func printRecord(w io.Writer, data any) {
	record, ok := data.(map[string]any)
	if !ok {
		_, _ = fmt.Fprintf(w, "%v\n", data)
		return
	}

	keys := make([]string, 0, len(record))
	for key := range record {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		_, _ = fmt.Fprintf(w, "%s\t%v\n", key, record[key])
	}
}
