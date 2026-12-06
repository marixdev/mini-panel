package store

import (
	"testing"
)

func TestPHPBackendRoundTripAndSwitch(t *testing.T) {
	st, _ := open(t)
	s := phpSite("alpha", "alpha.example.com")
	s.PHPBackend = "apache"
	if e := st.AddSite(s); e != nil {
		t.Fatal(e)
	}
	got, e := st.GetSite(s.Name)
	if e != nil || !got.Apache() {
		t.Fatalf("%+v %v", got, e)
	}
	got.PHPBackend = "nginx"
	if e = st.UpdateSite(got); e != nil {
		t.Fatal(e)
	}
	got, e = st.GetSite(s.Name)
	if e != nil || got.PHPBackend != "nginx" {
		t.Fatalf("%+v %v", got, e)
	}
	got.PHPBackend = "apache; bad"
	if st.UpdateSite(got) == nil {
		t.Fatal("unsafe backend accepted")
	}
}
