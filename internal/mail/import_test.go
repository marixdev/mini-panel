package mail

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

func TestMailboxImports(t *testing.T) {
	var book bytes.Buffer
	z := zip.NewWriter(&book)
	for name, file := range map[string]string{
		"xl/workbook.xml":            `<workbook xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet r:id="first"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships><Relationship Id="first" Target="/xl/worksheets/sheet5.xml"/></Relationships>`,
		"xl/worksheets/sheet5.xml":   `<worksheet><sheetData><row><c r="A1" t="s"><v>0</v></c><c r="C1"><v>25</v></c></row></sheetData></worksheet>`,
		"xl/sharedStrings.xml":       `<sst><si><r><t>alice</t></r><r><t>@example.com</t></r></si></sst>`,
	} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(file)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		ext   string
		data  []byte
		quota int
	}{
		{".csv", []byte("\ufeffaddress,password,quota_mb\nalice,,25\n"), 25},
		{".txt", []byte("alice@example.com\r\n"), 0},
		{".xlsx", book.Bytes(), 25},
	} {
		got, err := ParseMailboxImport(tt.ext, tt.data, "example.com")
		if err != nil || len(got) != 1 || got[0].Address != "alice@example.com" || got[0].QuotaMB != tt.quota {
			t.Errorf("%s: %+v, %v", tt.ext, got, err)
		}
	}
}

func TestMailboxImportRejectsForeignAndDuplicateRows(t *testing.T) {
	for _, data := range []string{"alice\nuser@other.com", "alice\nALICE", "alice,short", "alice,,-1", strings.Repeat("x\n", 51)} {
		if got, err := ParseMailboxImport(".csv", []byte(data), "example.com"); err == nil || got != nil {
			t.Fatalf("invalid import returned %v, %v", got, err)
		}
	}
}
