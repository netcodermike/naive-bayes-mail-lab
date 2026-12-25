package main

import "testing"

func TestClasses(t *testing.T) {
	m, e := train([]Example{{"work", "meeting project team"}, {"promo", "prize offer winner"}})
	if e != nil {
		t.Fatal(e)
	}
	s := classify(m, "team meeting")
	if s["work"] <= s["promo"] {
		t.Fatal(s)
	}
	if _, e = train(nil); e == nil {
		t.Fatal("accepted empty")
	}
	if len(classify(m, "unseen")) != 2 {
		t.Fatal("unknown token")
	}
}

func TestExtension(t *testing.T) {
	if best(map[string]float64{"b": -1, "a": -1, "c": -2}) != "a" {
		t.Fatal("tie")
	}
}
