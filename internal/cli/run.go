package cli

import (
 "fmt"
 "io"
 "github.com/dwightmulcahy/git-suggest-version/internal/history"
 "github.com/dwightmulcahy/git-suggest-version/internal/conventional"
 "github.com/dwightmulcahy/git-suggest-version/internal/output"
 "github.com/dwightmulcahy/git-suggest-version/internal/semver"
)

type Environment struct {
 In io.Reader
 Out, Err io.Writer
 Git history.Runner
 Terminal, InputTerminal bool
 NoColor, Term, Version string
}

func Run(args []string, e Environment) int {
 return run(args,e,calculate)
}

func run(args []string, e Environment, recommend func(history.State,string) (output.Result,error)) int {
 fail := func(err error) int { fmt.Fprintln(e.Err,"Error:",err); return 1 }
 o,err:=Parse(args)
 if err!=nil {return fail(err)}
 if o.Help {fmt.Fprint(e.Out,HelpText);return 0}
 if o.Version {fmt.Fprintln(e.Out,"git-suggest-version",e.Version);return 0}
 s,err:=history.Inspect(e.Git)
 if err!=nil {return fail(err)}
 r:=output.Result{Current:s.Current,Suggested:s.Current,Bump:"none"}
 switch {
 case s.Exact:
  r.Status,r.Reason="already_tagged","HEAD is already tagged"
 case !s.Commits:
  r.Status,r.Reason="no_commits","No new commits found"
 default:
  r,err=recommend(s,o.Override)
  if err!=nil {return fail(err)}
 }
 p:=output.Colors(o.Format,o.NoColor,e.Terminal,e.NoColor,e.Term)
 if err:=output.Render(e.Out,o.Format,r,p);err!=nil {return fail(err)}
 if r.Status!="ok" || !o.Create {return 0}
 dest:=e.Err
 if !o.Yes {
  if o.Format!="text" {return 0}
  fmt.Fprintln(e.Out)
  if e.InputTerminal {fmt.Fprintf(e.Err,"Create annotated tag %s locally? [y/N] ",r.Suggested)}
  var b [1]byte
  _,err:=io.ReadFull(e.In,b[:])
  fmt.Fprintln(e.Out)
  if err!=nil || (b[0]!='y' && b[0]!='Y') {
   fmt.Fprintf(e.Out,"%sSkipped tag creation.%s\n",p.Yellow,p.Reset)
   return 0
  }
  dest=e.Out
 }
 if err:=history.CreateTag(e.Git,r.Suggested,r.Reason);err!=nil {return fail(err)}
 fmt.Fprintf(dest,"%sSuccessfully created tag %s.%s\n",p.Green,r.Suggested,p.Reset)
 return 0
}

func calculate(s history.State, override string) (output.Result,error) {
 rec:=conventional.Analyze(s.Current,s.Subjects,s.Bodies,override)
 v,err:=semver.Parse(s.Current)
 if err!=nil {return output.Result{},err}
 next,err:=v.Bump(rec.Bump)
 if err!=nil {return output.Result{},err}
 return output.Result{Status:"ok",Current:s.Current,Suggested:next.String(),Bump:rec.Bump,Reason:rec.Reason},nil
}
