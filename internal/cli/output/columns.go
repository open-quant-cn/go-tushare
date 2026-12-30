package output

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
)

type column struct {
	name  string
	index int
	kind  reflect.Kind
}

type Columns []column

func ColumnsOf(t reflect.Type) Columns {
	cols := make(Columns, 0, t.NumField())
	for i := range t.NumField() {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name != "" && name != "-" {
			cols = append(cols, column{name, i, f.Type.Kind()})
		}
	}
	return cols
}

func (cols Columns) Names() []string {
	names := make([]string, len(cols))
	for i, c := range cols {
		names[i] = c.name
	}
	return names
}

func (cols Columns) Select(list string) (Columns, error) {
	available := make(map[string]column, len(cols))
	for _, c := range cols {
		available[c.name] = c
	}
	var selection Columns
	for key := range strings.SplitSeq(list, ",") {
		key = strings.TrimSpace(key)
		c, ok := available[key]
		if !ok {
			return nil, fmt.Errorf("empty, unknown or repeated --fields column %q", key)
		}
		selection = append(selection, c)
		delete(available, key)
	}
	return selection, nil
}

// Keep a view of the typed SDK slice. Only format cells when requested.
type result struct {
	Columns
	rows reflect.Value
}

func (r result) value(i, j int) reflect.Value {
	return r.rows.Index(i).Elem().Field(r.Columns[j].index)
}

func (r result) stringAt(i, j int) string { return fmt.Sprint(r.value(i, j).Interface()) }

func (cols Columns) Render(ctx context.Context, w io.Writer, format, api string, rows any) error {
	r := result{cols, reflect.ValueOf(rows)}
	switch format {
	case "tui":
		return browse(ctx, api, r, nil)
	case "table":
		return r.table(w)
	case "csv":
		writer := csv.NewWriter(w)
		line := cols.Names()
		if err := writer.Write(line); err != nil {
			return err
		}
		for i := range r.rows.Len() {
			for j := range cols {
				line[j] = r.stringAt(i, j)
			}
			if err := writer.Write(line); err != nil {
				return err
			}
		}
		writer.Flush()
		return writer.Error()
	case "json":
		b := bufio.NewWriter(w)
		b.WriteByte('[')
		enc := json.NewEncoder(b)
		record := make(map[string]any, len(cols))
		for i := range r.rows.Len() {
			if i > 0 {
				b.WriteByte(',')
			}
			for j, c := range cols {
				record[c.name] = r.value(i, j).Interface()
			}
			if err := enc.Encode(record); err != nil {
				return err
			}
		}
		b.WriteString("]\n")
		return b.Flush()
	}
	return fmt.Errorf("invalid format %q", format)
}

func (r result) table(w io.Writer) error {
	t := table.NewWriter()
	style := table.StyleDefault
	style.Format.Header = text.FormatDefault
	t.SetStyle(style)
	header := make(table.Row, len(r.Columns))
	var cfg []table.ColumnConfig
	for i, c := range r.Columns {
		header[i] = c.name
		align := text.AlignRight
		if c.kind == reflect.String {
			align = text.AlignLeft
		}
		cfg = append(cfg, table.ColumnConfig{Number: i + 1, Align: align})
	}
	t.SetColumnConfigs(cfg)
	t.AppendHeader(header)
	for i := range r.rows.Len() {
		row := make(table.Row, len(header))
		for j := range row {
			row[j] = r.stringAt(i, j)
		}
		t.AppendRow(row)
	}
	str := t.Render()
	if r.rows.Len() == 0 {
		str += "\n0 rows"
	}
	_, err := fmt.Fprintln(w, str)
	return err
}
