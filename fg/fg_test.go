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
	for grade, ok := range map[string]bool{"0.0": true, "10.0": true, "7.25": true, "": false, "abc": false, "10.5": false, "-1": false} {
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
