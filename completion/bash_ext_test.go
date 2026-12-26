package completion_test

import (
	"bytes"
	"os"
	"os/exec"
	"testing"

	"go.bbkane.com/warg/completion"
)

func TestBashPathCompletionWithoutCompopt(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("Bash is not installed")
	}

	var script bytes.Buffer
	// Bash 3.2 (shipped with macOS) does not have compopt.
	script.WriteString("enable -n compopt 2>/dev/null || :\n")
	completion.BashCompletionScriptWrite(&script, "testappcmd")
	script.WriteString(`
mkdir "a directory" || exit 1
: > "a file" || exit 1

testappcmd() {
	[[ $1 == --completion-bash && $2 == manual ]] || return 1
	case "$3" in
	--dirs) echo COMPLETION_TYPE_DIRECTORIES ;;
	--dirs-files) echo COMPLETION_TYPE_DIRECTORIES_FILES ;;
	esac
}

reply() {
	COMP_WORDS=(testappcmd manual "$1" "$2")
	COMP_CWORD=3
	_testappcmd_bash_autocomplete
	printf '%s\n' "${COMPREPLY[@]}"
}

reply --dirs ""
reply --dirs-files "a f"
`)

	cmd := exec.Command(bash, "--noprofile", "--norc")
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "LC_ALL=C"}
	cmd.Dir = t.TempDir()
	cmd.Stdin = &script
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Bash failed: %v\n%s", err, out)
	}
	if got, want := string(out), "a directory\na file\n"; got != want {
		t.Fatalf("Got completions %q, want %q", got, want)
	}
}
