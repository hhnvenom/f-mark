package fg

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// Every .fg file in the project root must survive decode → encode unchanged.
func TestRoundTripSampleFiles(t *testing.T) {
	paths, _ := filepath.Glob("../*.fg")
	if len(paths) == 0 {
		t.Skip("no sample .fg files")
	}
	for _, p := range paths {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		f, err := Decode(raw)
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		if !bytes.Equal(f.Encode(), raw) {
			t.Errorf("%s: round trip is not byte-identical", p)
		}
		if err := f.Validate(); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
}

func TestEscapingRoundTrip(t *testing.T) {
	in := &File{Version: "1.0", Login: "a&b", Classes: []Class{{
		Subject: "S<1>", Class: "C",
		Components: []string{"[G]Quiz & Lab"},
		Students:   []Student{{Roll: "R1", Name: "Nguyễn \"A\"", Grades: []Grade{{Component: "[G]Quiz & Lab", Grade: "8.5"}}}},
	}}}
	out, err := Decode(in.Encode())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out.XML(), in.XML()) {
		t.Errorf("got %s\nwant %s", out.XML(), in.XML())
	}
	if out.Login != "a&b" || out.Classes[0].Subject != "S<1>" {
		t.Errorf("unescape failed: %+v", out)
	}
}

func TestValidate(t *testing.T) {
	mk := func(grade string) *File {
		return &File{Classes: []Class{{Students: []Student{{Roll: "R", Grades: []Grade{{Component: "c", Grade: grade}}}}}}}
	}
	for grade, ok := range map[string]bool{"0.0": true, "10.0": true, "7.25": true, "": true, " ": false, "abc": false, "10.5": false, "-1": false} {
		if err := mk(grade).Validate(); (err == nil) != ok {
			t.Errorf("grade %q: err=%v, want ok=%v", grade, err, ok)
		}
	}
}

// The school's tool can leave the tail of an older, longer file after
// </TeacherGrade>, sometimes starting with half a hex pair.
func TestTrailingLeftoverIsIgnored(t *testing.T) {
	in := &File{Version: "1.0", Classes: []Class{{Subject: "S", Class: "C", Components: []string{"[G]Quiz 1"},
		Students: []Student{{Roll: "R1", Name: "A", Grades: []Grade{{Component: "[G]Quiz 1", Grade: "8.0"}}}}}}}
	old := (&File{Version: "1.0", Classes: []Class{{Subject: "OLD", Class: "C", Components: []string{"[G]Quiz 1", "[G]Quiz 2"}}}}).Encode()
	for name, tail := range map[string][]byte{
		"half pair":    append([]byte("\r\nB"), old[len(old)-120:]...),
		"aligned pair": append([]byte("\r\n"), old[len(old)-120:]...),
	} {
		raw := append(append(in.Encode(), tail...), "\r\n"...)
		out, err := Decode(raw)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !bytes.Equal(out.XML(), in.XML()) {
			t.Errorf("%s: document changed", name)
		}
	}
	if _, err := Decode([]byte("3c 54 65 B 61")); err == nil {
		t.Error("broken hex before the end of the document must still fail")
	}
}

// The school's tool writes a grade not entered yet as <Grade xsi:nil="true" />:
// it must load as blank, pass validation and be written back the same way.
func TestNilGrade(t *testing.T) {
	xml := `<?xml version="1.0" encoding="utf-8"?>
<TeacherGrade xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
  <SubjectClassGrades><SubjectClassGrade><Subject>S</Subject><Class>C</Class>
    <Students><Student><Roll>R1</Roll><Name>A</Name><Grades>
      <GradeComponent><Component>[G]Quiz 1</Component><Grade>7</Grade></GradeComponent>
      <GradeComponent><Component>[G]Bảo vệ</Component><Grade xsi:nil="true" /></GradeComponent>
    </Grades></Student></Students>
    <Components><string>[G]Quiz 1</string><string>[G]Bảo vệ</string></Components>
  </SubjectClassGrade></SubjectClassGrades>
</TeacherGrade>`
	f, err := Decode([]byte(xml))
	if err != nil {
		t.Fatal(err)
	}
	if g := f.Classes[0].Students[0].Grades[1].Grade; g != "" {
		t.Fatalf("nil grade read as %q", g)
	}
	if err := f.Validate(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(f.XML(), []byte(`<Component>[G]Bảo vệ</Component><Grade xsi:nil="true" /></GradeComponent>`)) {
		t.Errorf("nil grade not written back: %s", f.XML())
	}
	again, err := Decode(f.Encode())
	if err != nil || !bytes.Equal(again.XML(), f.XML()) {
		t.Errorf("round trip changed the file: %v", err)
	}
}
