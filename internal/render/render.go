// Package render converts markdown into inline-styled HTML suitable for
// pasting into the WeChat official account editor. WeChat strips classes
// and ids on paste, so every style must be inline.
package render

import (
	"bytes"
	"fmt"
	"html"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// Style carries the visual knobs for the WeChat-friendly output.
type Style struct {
	FontSize  int    // px
	BodyColor string // main text color
	LinkColor string
}

// DefaultStyle matches the look most WeChat articles use.
func DefaultStyle() Style {
	return Style{
		FontSize:  16,
		BodyColor: "#3f3f3f",
		LinkColor: "#576b95",
	}
}

// Render converts markdown source to an HTML fragment (no <html>/<head>
// wrapper) ready for the WeChat editor. When standalone is true, it returns
// a complete HTML document for browser preview.
func Render(src []byte, style Style, standalone bool) ([]byte, error) {
	// Strip a UTF-8 BOM left by Windows editors; it would otherwise swallow
	// the first heading.
	src = bytes.TrimPrefix(src, []byte{0xEF, 0xBB, 0xBF})

	md := goldmark.New(goldmark.WithExtensions(extension.Table, extension.Strikethrough, extension.Linkify))
	reader := text.NewReader(src)
	doc := md.Parser().Parse(reader)

	var buf bytes.Buffer
	r := &renderer{style: style, source: src}
	if err := r.walk(&buf, doc); err != nil {
		return nil, err
	}
	frag := buf.Bytes()

	if !standalone {
		return frag, nil
	}
	// Standalone preview page: shows the rendered layout plus a one-click
	// "copy HTML" button so drag-and-drop users never have to touch the
	// source code (browser copy would grab rendered text, not markup).
	var out bytes.Buffer
	escapedFrag := html.EscapeString(string(frag))
	fmt.Fprintf(&out, `<!DOCTYPE html><html><head><meta charset="utf-8">`)
	fmt.Fprintf(&out, `<meta name="viewport" content="width=device-width, initial-scale=1">`)
	fmt.Fprintf(&out, `<title>md2wechat preview</title></head><body style="margin:0;padding:24px;background:#f5f5f5;font-family:Segoe UI,Microsoft YaHei,sans-serif;">`)
	fmt.Fprintf(&out, `<div style="max-width:677px;margin:0 auto;">`)
	fmt.Fprintf(&out, `<div style="background:#07C160;color:#fff;padding:10px 16px;border-radius:6px;margin-bottom:16px;text-align:center;font-size:15px;">`)
	fmt.Fprintf(&out, `公众号排版预览（点击下面按钮复制排版代码）</div>`)
	fmt.Fprintf(&out, `<button onclick="copyHtml()" style="width:100%%;padding:12px 0;font-size:16px;border:none;border-radius:6px;background:#07C160;color:#fff;cursor:pointer;margin-bottom:16px;font-family:inherit;">`)
	fmt.Fprintf(&out, `复制排版代码 → 去公众号粘贴</button>`)
	fmt.Fprintf(&out, `<div id="copied" style="display:none;background:#e8f5e9;color:#1b5e20;padding:8px 12px;border-radius:6px;margin-bottom:16px;text-align:center;">已复制！现在到公众号编辑器里按 Ctrl+V 粘贴即可。</div>`)
	fmt.Fprintf(&out, `<div style="background:#fff;padding:32px 24px;border-radius:8px;box-shadow:0 1px 4px rgba(0,0,0,.08);">`)
	out.Write(frag)
	fmt.Fprintf(&out, `</div></div>`)
	fmt.Fprintf(&out, `<textarea id="md2wechat-html" style="position:absolute;left:-9999px;top:0;">%s</textarea>`, escapedFrag)
	fmt.Fprintf(&out, `<script>function copyHtml(){var t=document.getElementById('md2wechat-html');t.style.left='0';t.style.position='fixed';t.focus();t.select();t.setSelectionRange(0,t.value.length);document.execCommand('copy');t.style.left='-9999px';t.style.position='absolute';document.getElementById('copied').style.display='block';}</script>`)
	fmt.Fprintf(&out, `</body></html>`)
	return out.Bytes(), nil
}

type renderer struct {
	style  Style
	source []byte
}

func (r *renderer) walk(buf *bytes.Buffer, n ast.Node) error {
	return ast.Walk(n, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		status, err := r.visit(buf, node, entering)
		if err != nil {
			return ast.WalkStop, err
		}
		return status, nil
	})
}

func (r *renderer) visit(buf *bytes.Buffer, node ast.Node, entering bool) (ast.WalkStatus, error) {
	switch n := node.(type) {
	case *ast.Document:
		return ast.WalkContinue, nil

	case *ast.Heading:
		if entering {
			level := clamp(n.Level, 1, 6)
			size := 24 - (level-1)*2
			fmt.Fprintf(buf, `<h%d style="margin:24px 0 12px;font-size:%dpx;line-height:1.4;color:#1a1a1a;font-weight:600;">`, level, size)
		} else {
			fmt.Fprintf(buf, `</h%d>`, clamp(n.Level, 1, 6))
		}
		return ast.WalkContinue, nil

	case *ast.Paragraph:
		if entering {
			fmt.Fprintf(buf, `<p style="margin:0 0 16px;line-height:1.75;color:%s;font-size:%dpx;">`, r.style.BodyColor, r.style.FontSize)
		} else {
			buf.WriteString(`</p>`)
		}
		return ast.WalkContinue, nil

	case *ast.Text:
		if entering {
			r.writeText(buf, n)
		}
		return ast.WalkContinue, nil

	case *ast.String:
		if entering {
			buf.WriteString(html.EscapeString(string(n.Value)))
		}
		return ast.WalkContinue, nil

	case *ast.CodeSpan:
		if entering {
			buf.WriteString(`<code style="background:#f0f0f0;color:#c7254e;padding:2px 5px;border-radius:3px;font-family:Menlo,Consolas,monospace;font-size:90%;word-break:break-all;">`)
		} else {
			buf.WriteString(`</code>`)
		}
		return ast.WalkContinue, nil

	case *ast.FencedCodeBlock, *ast.CodeBlock:
		if entering {
			buf.WriteString(`<pre style="background:#f7f7f7;border-radius:4px;padding:12px 14px;margin:0 0 16px;overflow-x:auto;"><code style="font-family:Menlo,Consolas,monospace;font-size:14px;line-height:1.6;color:#24292e;white-space:pre;">`)
			r.writeCodeLines(buf, n)
		} else {
			buf.WriteString(`</code></pre>`)
		}
		return ast.WalkSkipChildren, nil

	case *ast.Emphasis:
		if entering {
			if n.Level == 2 {
				buf.WriteString(`<strong>`)
			} else {
				buf.WriteString(`<em>`)
			}
		} else {
			if n.Level == 2 {
				buf.WriteString(`</strong>`)
			} else {
				buf.WriteString(`</em>`)
			}
		}
		return ast.WalkContinue, nil

	case *ast.Link:
		if entering {
			dest := html.EscapeString(string(n.Destination))
			fmt.Fprintf(buf, `<a href="%s" style="color:%s;text-decoration:none;">`, dest, r.style.LinkColor)
		} else {
			buf.WriteString(`</a>`)
		}
		return ast.WalkContinue, nil

	case *ast.Image:
		if entering {
			src := html.EscapeString(string(n.Destination))
			fmt.Fprintf(buf, `<img src="%s" style="max-width:100%%;border-radius:4px;margin:8px 0;"/>`, src)
		}
		return ast.WalkSkipChildren, nil

	case *ast.List:
		if entering {
			if n.IsOrdered() {
				buf.WriteString(`<ol style="margin:0 0 16px;padding-left:24px;line-height:1.75;color:` + r.style.BodyColor + `;">`)
			} else {
				buf.WriteString(`<ul style="margin:0 0 16px;padding-left:24px;line-height:1.75;color:` + r.style.BodyColor + `;">`)
			}
		} else {
			if n.IsOrdered() {
				buf.WriteString(`</ol>`)
			} else {
				buf.WriteString(`</ul>`)
			}
		}
		return ast.WalkContinue, nil

	case *ast.ListItem:
		if entering {
			buf.WriteString(`<li style="margin:4px 0;">`)
		} else {
			buf.WriteString(`</li>`)
		}
		return ast.WalkContinue, nil

	case *ast.Blockquote:
		if entering {
			fmt.Fprintf(buf, `<blockquote style="margin:0 0 16px;padding:8px 14px;border-left:4px solid #dfe2e5;background:#f9f9f9;color:#6a737d;border-radius:0 4px 4px 0;">`)
		} else {
			buf.WriteString(`</blockquote>`)
		}
		return ast.WalkContinue, nil

	case *east.Table:
		if entering {
			buf.WriteString(`<table style="border-collapse:collapse;margin:0 0 16px;width:100%%;font-size:14px;line-height:1.6;">`)
		} else {
			buf.WriteString(`</table>`)
		}
		return ast.WalkContinue, nil

	case *east.TableHeader:
		if entering {
			buf.WriteString(`<thead>`)
		} else {
			buf.WriteString(`</thead>`)
		}
		return ast.WalkContinue, nil

	case *east.TableRow:
		if entering {
			buf.WriteString(`<tr>`)
		} else {
			buf.WriteString(`</tr>`)
		}
		return ast.WalkContinue, nil

	case *east.TableCell:
		tag := "td"
		if _, isHeader := n.Parent().(*east.TableHeader); isHeader {
			tag = "th"
		}
		align := ""
		switch n.Alignment {
		case east.AlignLeft:
			align = "text-align:left;"
		case east.AlignRight:
			align = "text-align:right;"
		case east.AlignCenter:
			align = "text-align:center;"
		}
		if entering {
			style := "border:1px solid #dfe2e5;padding:8px 12px;" + align
			fmt.Fprintf(buf, `<%s style="%s">`, tag, style)
		} else {
			fmt.Fprintf(buf, `</%s>`, tag)
		}
		return ast.WalkContinue, nil

	case *ast.ThematicBreak:
		if entering {
			buf.WriteString(`<hr style="border:none;border-top:1px solid #e5e5e5;margin:24px 0;"/>`)
		}
		return ast.WalkContinue, nil

	case *ast.AutoLink:
		if entering {
			label := html.EscapeString(string(n.Text(r.source)))
			fmt.Fprintf(buf, `<a href="%s" style="color:%s;text-decoration:none;">%s</a>`, label, r.style.LinkColor, label)
		}
		return ast.WalkSkipChildren, nil

	case *ast.TextBlock:
		// Text content inside list items and other containers; children
		// (Text nodes) render naturally via the Text case.
		return ast.WalkContinue, nil

	case *ast.HTMLBlock:
		// Escape raw HTML blocks so pasted content cannot inject markup.
		if entering {
			buf.WriteString(html.EscapeString(string(n.Text(r.source))))
		}
		return ast.WalkSkipChildren, nil

	default:
		// Unknown nodes render their children without decoration.
		return ast.WalkContinue, nil
	}
}

// writeCodeLines emits the raw content of a code block, HTML-escaped.
func (r *renderer) writeCodeLines(buf *bytes.Buffer, n ast.Node) {
	type lineLister interface {
		Lines() *text.Segments
	}
	ll, ok := n.(lineLister)
	if !ok {
		return
	}
	segments := ll.Lines()
	if segments == nil {
		return
	}
	for i := 0; i < segments.Len(); i++ {
		seg := segments.At(i)
		buf.WriteString(html.EscapeString(string(seg.Value(r.source))))
		buf.WriteString("\n")
	}
}

// writeText escapes and writes text content, preserving soft line breaks.
func (r *renderer) writeText(buf *bytes.Buffer, n ast.Node) {
	t, ok := n.(*ast.Text)
	if !ok {
		return
	}
	text := t.Value(r.source)
	if t.SoftLineBreak() {
		buf.WriteString(html.EscapeString(string(text)))
		buf.WriteString("\n")
		return
	}
	buf.WriteString(html.EscapeString(string(text)))
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
