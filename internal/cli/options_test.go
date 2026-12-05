package cli

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want Options
	}{
		{"defaults", nil, Options{Format:"text"}},
		{"tag only", []string{"--tag-only"}, Options{Format:"tag-only"}},
		{"JSON", []string{"--json"}, Options{Format:"json"}},
		{"last format wins", []string{"--json","--tag-only"}, Options{Format:"tag-only"}},
		{"short create", []string{"-c"}, Options{Format:"text", Create:true}},
		{"long create", []string{"--create"}, Options{Format:"text", Create:true}},
		{"short yes", []string{"-y"}, Options{Format:"text", Create:true, Yes:true}},
		{"long yes", []string{"--yes"}, Options{Format:"text", Create:true, Yes:true}},
		{"no color", []string{"--no-color"}, Options{Format:"text", NoColor:true}},
		{"short major", []string{"-M"}, Options{Format:"text", Override:"major"}},
		{"long major", []string{"--major"}, Options{Format:"text", Override:"major"}},
		{"short minor", []string{"-m"}, Options{Format:"text", Override:"minor"}},
		{"long minor", []string{"--minor"}, Options{Format:"text", Override:"minor"}},
		{"short patch", []string{"-p"}, Options{Format:"text", Override:"patch"}},
		{"long patch", []string{"--patch"}, Options{Format:"text", Override:"patch"}},
		{"repeat override", []string{"-M","--major"}, Options{Format:"text", Override:"major"}},
		{"combined", []string{"-m","-y","--json","--no-color"}, Options{Format:"json", Create:true, Yes:true, Override:"minor", NoColor:true}},
		{"short help", []string{"-h"}, Options{Format:"text", Help:true}},
		{"long help", []string{"--help","--unknown"}, Options{Format:"text", Help:true}},
		{"short version", []string{"-V"}, Options{Format:"text", Version:true}},
		{"long version", []string{"-y","--version","--unknown"}, Options{Format:"text", Create:true, Yes:true, Version:true}},
	} {
		t.Run(tc.name,func(t *testing.T){
			got,err:=Parse(tc.args)
			if err!=nil || got!=tc.want {t.Fatalf("got %+v, %v; want %+v",got,err,tc.want)}
		})
	}
}

func TestParseErrors(t *testing.T) {
	for _, tc := range []struct{ args []string; want string }{
		{[]string{"--unknown"}, "Unknown argument '--unknown'"},
		{[]string{"-M","-m","-y"}, "mutually exclusive"},
		{[]string{"--patch","--major"}, "mutually exclusive"},
		{[]string{"-m","-p"}, "mutually exclusive"},
		{[]string{"--unknown","--help"}, "Unknown argument"},
	} {
		_,err:=Parse(tc.args)
		if err==nil || !strings.Contains(err.Error(),tc.want){t.Fatalf("%v: got %v, want %q",tc.args,err,tc.want)}
	}
}

func TestHelpText(t *testing.T) {
	for _,flag:=range []string{"--tag-only","--json","--create","--yes","--major","--minor","--patch","--no-color","--version","--help"} {
		if !strings.Contains(HelpText,flag){t.Errorf("help missing %s",flag)}
	}
}
