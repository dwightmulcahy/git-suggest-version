package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestColors(t *testing.T) {
	want := Palette{"\x1b[1m", "\x1b[0m", "\x1b[32m", "\x1b[33m", "\x1b[31m", "\x1b[36m"}
	if got := Colors("text", false, true, "", "xterm"); got != want {
		t.Fatalf("got %+v want %+v", got, want)
	}
	for _, tc := range []struct {
		format string
		disabled, terminal bool
		noColor, term string
	}{
		{"json", false, true, "", "xterm"},
		{"tag-only", false, true, "", "xterm"},
		{"text", true, true, "", "xterm"},
		{"text", false, false, "", "xterm"},
		{"text", false, true, "1", "xterm"},
		{"text", false, true, "", "dumb"},
		{"text", false, true, "", ""},
	} {
		if got := Colors(tc.format,tc.disabled,tc.terminal,tc.noColor,tc.term); got != (Palette{}) {
			t.Errorf("unexpected colors for %+v: %+v",tc,got)
		}
	}
}

func TestRender(t *testing.T) {
	r := Result{"ok","v1.2.3","v1.3.0","minor","Found new feature -> abc feat: new"}
	var b bytes.Buffer
	if err:=Render(&b,"text",r,Palette{});err!=nil { t.Fatal(err) }
	want:="Current tag:  v1.2.3\nSuggested:    v1.3.0 (minor bump)\nReason:       Found new feature -> abc feat: new\n"
	if b.String()!=want { t.Fatalf("got %q want %q",b.String(),want) }
	b.Reset()
	if err:=Render(&b,"tag-only",r,Palette{});err!=nil || b.String()!="v1.3.0\n" {t.Fatalf("%q %v",b.String(),err)}
	b.Reset()
	r.Reason="quotes \" \\ café \t \x01 \x1b <>&"
	if err:=Render(&b,"json",r,Palette{});err!=nil {t.Fatal(err)}
	var got Result
	if err:=json.Unmarshal(b.Bytes(),&got);err!=nil || got!=r {t.Fatalf("%+v %v",got,err)}
	if strings.Contains(b.String(),"\x1b") {t.Fatal("raw escape in JSON")}
	for _,tc:=range []struct{status,want string}{
		{"already_tagged","Current commit is already tagged as 'v1.2.3'. No upgrade recommended.\n"},
		{"no_commits","No new commits found since tag 'v1.2.3'.\n"},
	}{
		r.Status=tc.status
		r.Suggested=r.Current
		r.Bump="none"
		b.Reset()
		if err:=Render(&b,"text",r,Palette{});err!=nil || b.String()!=tc.want {t.Fatalf("%q %v",b.String(),err)}
	}
	r.Status="ok"
	p:=Colors("text",false,true,"","xterm")
	for _,tc:=range []struct{bump,color string}{{"major",p.Red},{"minor",p.Yellow},{"patch",p.Green}}{
		r.Bump=tc.bump
		b.Reset()
		if err:=Render(&b,"text",r,p);err!=nil || !strings.Contains(b.String(),tc.color+tc.bump+" bump"+p.Reset){t.Fatalf("%q %v",b.String(),err)}
	}
	if err:=Render(&b,"invalid",r,p);err==nil {t.Fatal("expected format error")}
}

type brokenWriter struct{}
func (brokenWriter) Write([]byte)(int,error){return 0,errors.New("write failed")}

func TestWriteErrors(t *testing.T){
	for _,format:=range []string{"tag-only","json","text"}{
		for _,status:=range []string{"ok","already_tagged","no_commits"}{
			if err:=Render(brokenWriter{},format,Result{Status:status},Palette{});err==nil {t.Fatalf("%s %s: expected error",format,status)}
		}
	}
}
