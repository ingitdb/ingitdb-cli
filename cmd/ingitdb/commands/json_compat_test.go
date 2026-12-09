package commands

import (
	"bytes"
	jsonv1 "encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestCommandsJSONLegacyCompatibility(t *testing.T) {
	t.Parallel()

	t.Run("writeDemoResult", func(t *testing.T) {
		res := demoResult{
			App:       "todo",
			Installed: true,
			Path:      "/tmp/a&b<c>",
			Lists:     nil,
		}
		var got bytes.Buffer
		if err := writeDemoResult(&got, res, "json", "linux"); err != nil {
			t.Fatalf("writeDemoResult: %v", err)
		}
		expectedInput := res
		expectedInput.Next = demoNextSteps(res.Path, "linux")
		wantBytes, err := jsonv1.MarshalIndent(expectedInput, "", "  ")
		if err != nil {
			t.Fatalf("legacy marshal: %v", err)
		}
		wantBytes = append(wantBytes, '\n')
		if !bytes.Equal(got.Bytes(), wantBytes) {
			t.Fatalf("got:\n%s\nwant:\n%s", got.String(), string(wantBytes))
		}
	})

	t.Run("emitNode", func(t *testing.T) {
		var node yaml.Node
		if err := yaml.Unmarshal([]byte("z: 1\na: \"<tag>&val\"\nnil_list: null\n"), &node); err != nil {
			t.Fatalf("yaml unmarshal: %v", err)
		}
		var got bytes.Buffer
		if err := emitNode(&got, &node, "json"); err != nil {
			t.Fatalf("emitNode: %v", err)
		}
		var v any
		_ = node.Decode(&v)
		wantBytes, err := jsonv1.MarshalIndent(v, "", "  ")
		if err != nil {
			t.Fatalf("legacy marshal: %v", err)
		}
		want := string(wantBytes) + "\n"
		if got.String() != want {
			t.Fatalf("got:\n%s\nwant:\n%s", got.String(), want)
		}
	})

	t.Run("renderDiff", func(t *testing.T) {
		report := &diffReport{
			From: "HEAD~1",
			To:   "HEAD",
			Summary: []collectionCount{
				{Collection: "items", Added: 1},
			},
			Records: []recordChange{
				{
					Collection: "items",
					Key:        "k<1>&",
					Kind:       diffAdded,
				},
			},
		}
		var got bytes.Buffer
		if err := renderDiff(&got, report, "record", "json"); err != nil {
			t.Fatalf("renderDiff: %v", err)
		}
		var want bytes.Buffer
		if err := jsonv1.NewEncoder(&want).Encode(diffView(report, "record")); err != nil {
			t.Fatalf("legacy encode: %v", err)
		}
		if !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Fatalf("got:\n%s\nwant:\n%s", got.String(), want.String())
		}
	})

	t.Run("queryAndSelectOutput", func(t *testing.T) {
		records := []map[string]any{
			{"z": []any(nil), "a": "<>&", "m": map[string]any{"b": 2, "a": 1}},
		}
		var gotList bytes.Buffer
		if err := writeJSON(&gotList, records); err != nil {
			t.Fatalf("writeJSON: %v", err)
		}
		wantList, err := jsonv1.MarshalIndent(records, "", "  ")
		if err != nil {
			t.Fatalf("legacy marshal list: %v", err)
		}
		if gotList.String() != string(wantList)+"\n" {
			t.Fatalf("writeJSON mismatch:\ngot:\n%s\nwant:\n%s", gotList.String(), string(wantList)+"\n")
		}

		var gotNil bytes.Buffer
		if err := writeJSON(&gotNil, nil); err != nil {
			t.Fatalf("writeJSON nil: %v", err)
		}
		if strings.TrimSpace(gotNil.String()) != "null" {
			t.Fatalf("writeJSON(nil) = %q, want null", gotNil.String())
		}

		var gotSingle bytes.Buffer
		if err := writeSingleRecord(&gotSingle, records[0], "json", nil); err != nil {
			t.Fatalf("writeSingleRecord: %v", err)
		}
		wantSingle, err := jsonv1.MarshalIndent(records[0], "", "  ")
		if err != nil {
			t.Fatalf("legacy marshal single: %v", err)
		}
		if gotSingle.String() != string(wantSingle)+"\n" {
			t.Fatalf("writeSingleRecord mismatch:\ngot:\n%s\nwant:\n%s", gotSingle.String(), string(wantSingle)+"\n")
		}

		cellGot := formatCSVCell(records[0])
		cellWant, err := jsonv1.Marshal(records[0])
		if err != nil {
			t.Fatalf("legacy marshal cell: %v", err)
		}
		if cellGot != string(cellWant) {
			t.Fatalf("formatCSVCell = %q, want %q", cellGot, string(cellWant))
		}
	})
}
