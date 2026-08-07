// Command md2wechat converts markdown into inline-styled HTML that can be
// pasted directly into the WeChat official account editor.
// It also works as a general "markdown to inline-styled HTML" converter
// for emails and other rich-text platforms.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/configcrate/md2wechat/internal/render"
)

// version is overridable at build time:
//
//	go build -ldflags "-X main.version=x.y.z"
var version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("md2wechat", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		outFile    = fs.String("o", "", "output file (default: stdout)")
		standalone = fs.Bool("standalone", false, "emit a complete HTML document for browser preview")
		fontSize   = fs.Int("font-size", 16, "base font size in px")
		bodyColor  = fs.String("color", "#3f3f3f", "main text color")
		linkColor  = fs.String("link-color", "#576b95", "link color")
		showVer    = fs.Bool("version", false, "print version and exit")
	)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "md2wechat %s - markdown to WeChat-editor-ready HTML\n\n", version)
		fmt.Fprintf(stderr, "md2wechat %s - 将 Markdown 转换为可直接粘贴到微信公众号编辑器的排版 HTML\n\n", version)
		fmt.Fprintf(stderr, "Usage / 用法:\n  md2wechat [flags] <input.md>\n\nExamples / 示例:\n")
		fmt.Fprintf(stderr, "  md2wechat article.md                  # HTML fragment to stdout\n")
		fmt.Fprintf(stderr, "  md2wechat article.md -o out.html      # write to file\n")
		fmt.Fprintf(stderr, "  md2wechat article.md --standalone     # full HTML for preview\n")
		fmt.Fprintf(stderr, "  md2wechat article.md -o out.html      # 输出到文件\n\nFlags / 参数:\n")
		fs.PrintDefaults()
	}
	// Flags may appear before or after the input file.
	args = reorderFlags(args, "--o", "--font-size", "--color", "--link-color")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *showVer {
		fmt.Fprintln(stdout, version)
		return 0
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}

	src, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	style := render.Style{
		FontSize:  *fontSize,
		BodyColor: *bodyColor,
		LinkColor: *linkColor,
	}
	out, err := render.Render(src, style, *standalone)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	if *outFile == "" {
		stdout.Write(out)
		if !strings.HasSuffix(string(out), "\n") {
			fmt.Fprintln(stdout)
		}
	} else {
		if err := os.WriteFile(*outFile, out, 0o644); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		fmt.Fprintf(stderr, "written %s (%d bytes)\n", *outFile, len(out))
	}
	return 0
}

// reorderFlags moves flags (and their values) ahead of positional arguments
// so the standard flag package can parse them regardless of where the user
// placed them: `md2wechat article.md -o out.html` works the same as
// `md2wechat -o out.html article.md`.
func reorderFlags(args []string, valueFlags ...string) []string {
	val := map[string]bool{}
	for _, v := range valueFlags {
		val[v] = true
		if strings.HasPrefix(v, "--") {
			val["-"+strings.TrimPrefix(v, "--")] = true
		}
	}
	var flags, positional []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
			if val[a] && i+1 < len(args) {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		positional = append(positional, a)
	}
	return append(flags, positional...)
}
