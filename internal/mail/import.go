package mail

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
)

const ImportBytes = 256 << 10
const ImportRows = 50

type MailboxImport struct {
	Address, Password string
	QuotaMB           int
}

// ParseMailboxImport validates all rows before any mailbox is created.
func ParseMailboxImport(extension string, data []byte, domain string) ([]MailboxImport, error) {
	if len(data) == 0 || len(data) > ImportBytes {
		return nil, errors.New("empty file or file exceeds 256 KiB")
	}
	var rows [][]string
	switch strings.ToLower(extension) {
	case ".csv":
		r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})))
		r.FieldsPerRecord = -1
		for {
			row, err := r.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, errors.New("invalid CSV")
			}
			rows = append(rows, row)
			if len(rows) > ImportRows+1 {
				return nil, errors.New("too many mailbox rows")
			}
		}
	case ".txt":
		for _, line := range strings.Split(strings.TrimPrefix(string(data), "\ufeff"), "\n") {
			if line = strings.TrimSpace(line); line != "" {
				rows = append(rows, []string{line})
			}
		}
	case ".xlsx":
		var err error
		rows, err = mailboxSheet(data)
		if err != nil {
			return nil, err
		}
	default:
		return nil, errors.New("choose a CSV, XLSX or TXT file")
	}
	var boxes []MailboxImport
	seen := map[string]bool{}
	for i, row := range rows {
		if len(row) == 0 {
			continue
		}
		a := strings.ToLower(strings.TrimSpace(row[0]))
		if i == 0 && (a == "email" || a == "address") {
			continue
		}
		if a == "" && allEmpty(row) {
			continue
		}
		if len(row) > 3 || len(boxes) >= ImportRows {
			return nil, fmt.Errorf("row %d: expected up to three columns and at most %d mailboxes", i+1, ImportRows)
		}
		if !strings.Contains(a, "@") && domain != "" {
			a += "@" + domain
		}
		_, d, err := SplitAddress(a)
		if err != nil || (domain != "" && d != domain) || seen[a] {
			return nil, fmt.Errorf("row %d: invalid, duplicate or out-of-domain address", i+1)
		}
		seen[a] = true
		box := MailboxImport{Address: a}
		if len(row) > 1 {
			box.Password = row[1]
		}
		if box.Password != "" && ValidPassword(box.Password) != nil {
			return nil, fmt.Errorf("row %d: invalid password", i+1)
		}
		if len(row) > 2 && strings.TrimSpace(row[2]) != "" {
			box.QuotaMB, err = strconv.Atoi(strings.TrimSpace(row[2]))
			if err != nil || ValidQuota(box.QuotaMB) != nil {
				return nil, fmt.Errorf("row %d: invalid quota", i+1)
			}
		}
		boxes = append(boxes, box)
	}
	if len(boxes) == 0 {
		return nil, errors.New("no mailboxes found")
	}
	return boxes, nil
}

func allEmpty(row []string) bool {
	for _, col := range row {
		if strings.TrimSpace(col) != "" {
			return false
		}
	}
	return true
}

type sheetText struct {
	Text string `xml:"t"`
	Runs []struct {
		Text string `xml:"t"`
	} `xml:"r"`
}

func (s sheetText) String() string {
	var b strings.Builder
	b.WriteString(s.Text)
	for _, run := range s.Runs {
		b.WriteString(run.Text)
	}
	return b.String()
}

func mailboxSheet(data []byte) ([][]string, error) {
	book, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(book.File) > 128 {
		return nil, errors.New("invalid Excel workbook")
	}
	files := map[string]*zip.File{}
	for _, f := range book.File {
		files[f.Name] = f
	}
	decode := func(name string, dst any) error {
		f := files[name]
		if f == nil || f.UncompressedSize64 > 2<<20 {
			return errors.New("missing or oversized Excel data")
		}
		r, e := f.Open()
		if e != nil {
			return e
		}
		defer r.Close()
		payload, e := io.ReadAll(io.LimitReader(r, (2<<20)+1))
		if e != nil || len(payload) > 2<<20 {
			return errors.New("oversized Excel data")
		}
		return xml.Unmarshal(payload, dst)
	}
	var manifest struct {
		Sheets []struct {
			ID string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"sheets>sheet"`
	}
	var rels struct {
		Relations []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
			Mode   string `xml:"TargetMode,attr"`
		} `xml:"Relationship"`
	}
	if decode("xl/workbook.xml", &manifest) != nil || len(manifest.Sheets) == 0 || decode("xl/_rels/workbook.xml.rels", &rels) != nil {
		return nil, errors.New("invalid Excel workbook relationships")
	}
	sheet := ""
	for _, rel := range rels.Relations {
		if rel.ID == manifest.Sheets[0].ID && rel.Mode != "External" {
			sheet = path.Clean(path.Join("xl", rel.Target))
			if strings.HasPrefix(rel.Target, "/") {
				sheet = path.Clean(strings.TrimPrefix(rel.Target, "/"))
			}
		}
	}
	if !strings.HasPrefix(sheet, "xl/worksheets/") {
		return nil, errors.New("first Excel worksheet unavailable")
	}
	var shared struct {
		Items []sheetText `xml:"si"`
	}
	if files["xl/sharedStrings.xml"] != nil && decode("xl/sharedStrings.xml", &shared) != nil {
		return nil, errors.New("invalid Excel shared strings")
	}
	var input struct {
		Rows []struct {
			Cells []struct {
				Ref     string    `xml:"r,attr"`
				Type    string    `xml:"t,attr"`
				Value   string    `xml:"v"`
				Inline  sheetText `xml:"is"`
				Formula *string   `xml:"f"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	if decode(sheet, &input) != nil || len(input.Rows) > ImportRows+1 {
		return nil, errors.New("invalid worksheet or too many mailbox rows")
	}
	rows := make([][]string, 0, len(input.Rows))
	for _, record := range input.Rows {
		row := make([]string, 3)
		for _, cell := range record.Cells {
			if cell.Formula != nil {
				return nil, errors.New("Excel formulas are not supported")
			}
			col := strings.TrimRight(cell.Ref, "0123456789")
			if len(col) != 1 || col[0] < 'A' || col[0] > 'C' {
				if cell.Value != "" || cell.Inline.String() != "" {
					return nil, errors.New("Excel data must be in columns A to C")
				}
				continue
			}
			value := cell.Value
			switch cell.Type {
			case "s":
				n, e := strconv.Atoi(value)
				if e != nil || n < 0 || n >= len(shared.Items) {
					return nil, errors.New("invalid Excel string reference")
				}
				value = shared.Items[n].String()
			case "inlineStr":
				value = cell.Inline.String()
			}
			row[col[0]-'A'] = value
		}
		rows = append(rows, row)
	}
	return rows, nil
}
