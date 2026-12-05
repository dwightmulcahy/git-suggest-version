package cli

import (
 "bytes"
 "errors"
 "strings"
 "testing"
 "github.com/dwightmulcahy/git-suggest-version/internal/history"
 "github.com/dwightmulcahy/git-suggest-version/internal/output"
)

func TestRun(t *testing.T){
 for _,tc:=range []struct{
 name string
 args []string
 input, mode, want string
 code int
 }{
 {"help",[]string{"-h"},"","","Usage:",0},
 {"version",[]string{"-V"},"","","git-suggest-version development",0},
 {"bad",[]string{"--bad"},"","","Unknown argument",1},
 {"git error",nil,"","error","not a Git repository",1},
 {"exact",[]string{"--json","-y"},"","exact","already_tagged",0},
 {"empty",[]string{"--tag-only"},"","empty","v0.0.0",0},
 {"normal",[]string{"--tag-only"},"","","v1.2.4",0},
 {"yes",[]string{"--json","-y"},"","","Successfully created tag",0},
 {"prompt yes",[]string{"-c"},"Y","","Successfully created tag",0},
 {"prompt no",[]string{"-c"},"n","","Skipped tag creation",0},
 {"prompt EOF",[]string{"-c"},"","","Skipped tag creation",0},
 {"machine prompt",[]string{"--tag-only","-c"},"y","","v1.2.4",0},
 {"tag error",[]string{"-y"},"","tagerror","create local tag",1},
 }{
 t.Run(tc.name,func(t *testing.T){
 var out,stderr bytes.Buffer
 calls:=0
 git:=func(args ...string)(string,error){
 switch args[0] {
 case "rev-parse":
 if tc.mode=="error" {return "",errors.New("bad git")}
 if tc.mode=="empty" && args[1]=="--verify" {return "",errors.New("unborn")}
 return "ok",nil
 case "symbolic-ref":return "refs/heads/main",nil
 case "tag":
 switch args[1] {
 case "--points-at":if tc.mode=="exact" {return "v1.2.3",nil};return "",nil
 case "--merged":return "v1.2.3",nil
 default:calls++;if tc.mode=="tagerror" {return "",errors.New("tag exists")};return "",nil
 }
 case "log":return "abc fix: bug",nil
 }
 t.Fatalf("unexpected git call %v",args);return "",nil
 }
 code:=Run(tc.args,Environment{In:strings.NewReader(tc.input),Out:&out,Err:&stderr,Git:git,Version:"development",InputTerminal:true})
 if code!=tc.code || !strings.Contains(out.String()+stderr.String(),tc.want){t.Fatalf("code %d stdout %q stderr %q",code,out.String(),stderr.String())}
 if (tc.name=="yes"||tc.name=="prompt yes"||tc.name=="tag error")!=(calls==1){t.Fatalf("tag calls %d",calls)}
 })
 }
}

type failingOutput struct{}
func (failingOutput) Write([]byte)(int,error){return 0,errors.New("output failed")}

func TestRunFailures(t *testing.T){
 git:=func(args ...string)(string,error){
  if args[0]=="tag" {if args[1]=="--merged" {return "v1.2.3",nil};return "",nil}
  return "abc fix: bug",nil
 }
 var stderr bytes.Buffer
 e:=Environment{In:strings.NewReader(""),Out:failingOutput{},Err:&stderr,Git:git}
 if Run(nil,e)!=1 || !strings.Contains(stderr.String(),"output failed"){t.Fatal(stderr.String())}
 e.Out=&bytes.Buffer{}
 if run(nil,e,func(history.State,string)(output.Result,error){return output.Result{},errors.New("calculation failed")})!=1 || !strings.Contains(stderr.String(),"calculation failed"){t.Fatal(stderr.String())}
 for _,tc:=range []struct{current,override string}{{"invalid",""},{"v1.2.3","invalid"}}{
  if _,err:=calculate(history.State{Current:tc.current},tc.override);err==nil{t.Fatalf("expected error for %+v",tc)}
 }
}
