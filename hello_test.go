package main

import "testing"

func TestHello(t *testing.T){
	got := Hello("jeff");
	want := "Hello jeff";
	
	if (got != want){
		t.Errorf("got %q need wanted %q", got , want);
	}
}

