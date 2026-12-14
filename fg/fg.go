// Package fg reads and writes .fg grade files.
//
// A .fg file is an XML document (root <TeacherGrade>) whose UTF-8 bytes are
// stored as lowercase hex pairs separated by single spaces.
package fg

import (
	"bytes"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

type File struct {
	XMLName  xml.Name `xml:"TeacherGrade" json:"-"`
	Version  string   `xml:"Version" json:"version"`
	Semester string   `xml:"Semester" json:"semester"`
	Login    string   `xml:"Login" json:"login"`
	Password string   `xml:"Password" json:"password"`
	Classes  []Class  `xml:"SubjectClassGrades>SubjectClassGrade" json:"classes"`
}

type Class struct {
	Subject    string    `xml:"Subject" json:"subject"`
	Class      string    `xml:"Class" json:"class"`
	Students   []Student `xml:"Students>Student" json:"students"`
	Components []string  `xml:"Components>string" json:"components"`
}

type Student struct {
	Roll   string  `xml:"Roll" json:"roll"`
	Name   string  `xml:"Name" json:"name"`
	Grades []Grade `xml:"Grades>GradeComponent" json:"grades"`
}

type Grade struct {
	Component string `xml:"Component" json:"component"`
	Grade     string `xml:"Grade" json:"grade"`
}

var bom = []byte("\xef\xbb\xbf")

// IsPlainXML reports whether raw is an XML document rather than the hex form.
func IsPlainXML(raw []byte) bool {
	t := bytes.TrimPrefix(bytes.TrimSpace(raw), bom)
	return len(t) > 0 && t[0] == '<'
}

// Decode parses a .fg file: hex-encoded as written by the grading tool, or
// plain XML.
func Decode(raw []byte) (*File, error) {
	var xmlBytes []byte
	if IsPlainXML(raw) {
		xmlBytes = bytes.TrimPrefix(bytes.TrimSpace(raw), bom)
	} else {
		var err error
		if xmlBytes, err = decodeHex(raw); err != nil {
			return nil, err
		}
	}
	xmlBytes = trimAfterRoot(xmlBytes)
	var f File
	if err := xml.Unmarshal(xmlBytes, &f); err != nil {
		return nil, fmt.Errorf("XML không hợp lệ: %w", err)
	}
	f.Normalize()
	return &f, nil
}

var rootEnd = []byte("</TeacherGrade>")

// decodeHex turns the hex form into bytes. The school's grading tool sometimes
// overwrites a longer file without truncating it, leaving the tail of the old
// version (often starting mid-pair) after </TeacherGrade>: once the document
// is complete, an unreadable group ends the decoding instead of failing it.
func decodeHex(raw []byte) ([]byte, error) {
	out := make([]byte, 0, len(raw)/3+1)
	for _, tok := range bytes.Fields(raw) {
		b := make([]byte, hex.DecodedLen(len(tok)))
		_, err := hex.Decode(b, tok)
		if err == nil && len(tok)%2 != 0 {
			err = hex.ErrLength
		}
		if err != nil {
			if bytes.Contains(out, rootEnd) {
				return out, nil
			}
			return nil, fmt.Errorf("không phải định dạng .fg (hex) hay XML: %w", err)
		}
		out = append(out, b...)
	}
	return out, nil
}

// trimAfterRoot drops whatever follows the first </TeacherGrade> (a leftover
// tail of an older version); the tag cannot occur inside the document's text.
func trimAfterRoot(x []byte) []byte {
	if i := bytes.Index(x, rootEnd); i >= 0 {
		return x[:i+len(rootEnd)]
	}
	return x
}

// Normalize replaces nil slices with empty ones so JSON never contains null.
func (f *File) Normalize() {
	if f.Classes == nil {
		f.Classes = []Class{}
	}
	for i := range f.Classes {
		c := &f.Classes[i]
		if c.Students == nil {
			c.Students = []Student{}
		}
		if c.Components == nil {
			c.Components = []string{}
		}
		for j := range c.Students {
			if c.Students[j].Grades == nil {
				c.Students[j].Grades = []Grade{}
			}
		}
	}
}

// Validate checks the data before it is written to disk.
func (f *File) Validate() error {
	for _, c := range f.Classes {
		where := c.Subject + " · " + c.Class
		for _, s := range c.Students {
			if strings.TrimSpace(s.Roll) == "" {
				return fmt.Errorf("%s: có sinh viên thiếu mã (Roll)", where)
			}
			for _, g := range s.Grades {
				if g.Grade == "" { // not entered yet: written as <Grade xsi:nil="true" />
					continue
				}
				v, err := strconv.ParseFloat(g.Grade, 64)
				if err != nil || v < 0 || v > 10 {
					return fmt.Errorf("%s: điểm %q của %s (%s) không hợp lệ, phải trong khoảng 0–10",
						where, g.Grade, s.Roll, g.Component)
				}
			}
		}
	}
	return nil
}

const header = `<?xml version="1.0" encoding="utf-8"?>` +
	`<TeacherGrade xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema">`

// nilGrade is how the school's tool writes a grade not entered yet.
const nilGrade = `<Grade xsi:nil="true" />`

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// XML serializes the file the same way the original tool does: one line, no
// indentation, explicit open/close tags for empty elements.
func (f *File) XML() []byte {
	var b strings.Builder
	el := func(tag, text string) {
		b.WriteString("<" + tag + ">")
		escaper.WriteString(&b, text)
		b.WriteString("</" + tag + ">")
	}
	b.WriteString(header)
	el("Version", f.Version)
	el("Semester", f.Semester)
	el("Login", f.Login)
	el("Password", f.Password)
	b.WriteString("<SubjectClassGrades>")
	for _, c := range f.Classes {
		b.WriteString("<SubjectClassGrade>")
		el("Subject", c.Subject)
		el("Class", c.Class)
		b.WriteString("<Students>")
		for _, s := range c.Students {
			b.WriteString("<Student>")
			el("Roll", s.Roll)
			el("Name", s.Name)
			b.WriteString("<Grades>")
			for _, g := range s.Grades {
				b.WriteString("<GradeComponent>")
				el("Component", g.Component)
				if g.Grade == "" {
					b.WriteString(nilGrade)
				} else {
					el("Grade", g.Grade)
				}
				b.WriteString("</GradeComponent>")
			}
			b.WriteString("</Grades></Student>")
		}
		b.WriteString("</Students><Components>")
		for _, name := range c.Components {
			el("string", name)
		}
		b.WriteString("</Components></SubjectClassGrade>")
	}
	b.WriteString("</SubjectClassGrades></TeacherGrade>")
	return []byte(b.String())
}

// Encode returns the on-disk representation of the file.
func (f *File) Encode() []byte {
	src := f.XML()
	if len(src) == 0 {
		return nil
	}
	const digits = "0123456789abcdef"
	out := make([]byte, 0, len(src)*3)
	for i, c := range src {
		if i > 0 {
			out = append(out, ' ')
		}
		out = append(out, digits[c>>4], digits[c&0x0f])
	}
	return out
}

// Changes counts what differs between two versions of a file.
type Changes struct {
	Grades   int `json:"grades"`   // grade cells added, removed or changed
	Students int `json:"students"` // students added or removed
}

func Diff(a, b *File) Changes {
	type key struct{ subject, class, roll, component string }
	grades := func(f *File) (map[key]string, map[key]bool) {
		g, st := map[key]string{}, map[key]bool{}
		for _, c := range f.Classes {
			for _, s := range c.Students {
				st[key{c.Subject, c.Class, s.Roll, ""}] = true
				for _, gr := range s.Grades {
					g[key{c.Subject, c.Class, s.Roll, gr.Component}] = gr.Grade
				}
			}
		}
		return g, st
	}
	ga, sa := grades(a)
	gb, sb := grades(b)
	var ch Changes
	for k, v := range ga {
		if w, ok := gb[k]; !ok || w != v {
			ch.Grades++
		}
	}
	for k := range gb {
		if _, ok := ga[k]; !ok {
			ch.Grades++
		}
	}
	for k := range sa {
		if !sb[k] {
			ch.Students++
		}
	}
	for k := range sb {
		if !sa[k] {
			ch.Students++
		}
	}
	return ch
}
