// Command md2wechat converts markdown into inline-styled HTML that can be
// pasted directly into the WeChat official account editor.
// It also works as a general "markdown to inline-styled HTML" converter
// for emails and other rich-text platforms.
//
// Drag-and-drop usage: drop a .md file onto the executable (or run it
// without a terminal) and it writes an .html file next to the source file
// automatically.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/configcrate/md2wechat/internal/render"
	"golang.org/x/term"
)

// version is overridable at build time:
//
//	go build -ldflags "-X main.version=x.y.z"
var version = "0.1.2"

func main() {
	interactive := term.IsTerminal(int(os.Stdout.Fd()))
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, interactive))
}

func run(args []string, stdout, stderr io.Writer, interactive bool) int {
	fs := flag.NewFlagSet("md2wechat", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		outFile    = fs.String("o", "", "output file (default: stdout; auto-writes next to input when no terminal)")
		standalone = fs.Bool("standalone", false, "emit a complete HTML document for browser preview")
		fontSize   = fs.Int("font-size", 16, "base font size in px")
		bodyColor  = fs.String("color", "#3f3f3f", "main text color")
		linkColor  = fs.String("link-color", "#576b95", "link color")
		showVer    = fs.Bool("version", false, "print version and exit")
	)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "md2wechat %s - markdown to WeChat-editor-ready HTML\n\n", version)
		fmt.Fprintf(stderr, "md2wechat %s - 将 Markdown 转换为可直接粘贴到微信公众号编辑器的排版 HTML\n\n", version)
		fmt.Fprintf(stderr, "用法 / Usage:\n")
		fmt.Fprintf(stderr, "  1) 拖拽：把 .md 文件拖到 md2wechat 图标上，自动在同目录生成同名 .html\n")
		fmt.Fprintf(stderr, "  2) 命令：md2wechat [flags] <input.md>\n\n")
		fmt.Fprintf(stderr, "示例 / Examples:\n")
		fmt.Fprintf(stderr, "  md2wechat article.md                  # HTML fragment to stdout\n")
		fmt.Fprintf(stderr, "  md2wechat article.md -o out.html      # write to file\n")
		fmt.Fprintf(stderr, "  md2wechat article.md --standalone     # full HTML for preview\n\nFlags / 参数:\n")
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
		if interactive {
			fs.Usage()
			return 2
		}
		// Double-clicked with no file: show a friendly popup instead of
		// an invisible usage dump.
		showMessage("md2wechat 使用说明",
			"把 .md 文件拖到本程序图标上，就会自动生成同名 .html 文件。\n\n"+
				"生成后打开 html 文件预览，复制内容粘贴到微信公众号编辑器即可。")
		return 0
	}

	input := fs.Arg(0)
	src, err := os.ReadFile(input)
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

	switch decideOutputMode(*outFile, interactive) {
	case modeFile:
		if err := os.WriteFile(*outFile, out, 0o644); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		fmt.Fprintf(stderr, "written %s (%d bytes)\n", *outFile, len(out))

	case modeAutoFile:
		// No terminal (e.g. dragged onto the exe): write a standalone preview
		// page with a one-click copy button, next to the input file.
		preview, err := render.Render(src, style, true)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		target := strings.TrimSuffix(input, filepath.Ext(input)) + ".html"
		if err := os.WriteFile(target, preview, 0o644); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		showMessage("md2wechat 转换完成",
			"已生成："+target+"\n\n双击打开该文件，点绿色按钮复制排版代码，再到公众号编辑器里粘贴即可。")

	default:
		stdout.Write(out)
		if !strings.HasSuffix(string(out), "\n") {
			fmt.Fprintln(stdout)
		}
	}
	return 0
}

// outputMode decides where rendered HTML goes.
type outputMode int

const (
	modeStdout outputMode = iota
	modeFile
	modeAutoFile
)

// decideOutputMode: an explicit -o wins; otherwise interactive terminals get
// stdout and non-interactive launches (drag-and-drop, double-click) auto-write
// a file next to the input.
func decideOutputMode(outFile string, interactive bool) outputMode {
	if outFile != "" {
		return modeFile
	}
	if interactive {
		return modeStdout
	}
	return modeAutoFile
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
