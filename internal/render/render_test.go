package render

import (
	"strings"
	"testing"
)

func mustRender(t *testing.T, md string) string {
	t.Helper()
	out, err := Render([]byte(md), DefaultStyle(), false)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	return string(out)
}

func TestBasicElements(t *testing.T) {
	md := "# 标题\n\n段落**加粗**和*斜体*和`代码`和[链接](https://x.com)。"
	out := mustRender(t, md)

	for _, want := range []string{
		`<h1 style="`,
		`>标题</h1>`,
		`<p style="`,
		`<strong>加粗</strong>`,
		`<em>斜体</em>`,
		`<code style="`,
		`代码</code>`,
		`<a href="https://x.com" style="`,
		`链接</a>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	// Every style must be inline (WeChat strips classes).
	if strings.Contains(out, "class=") {
		t.Errorf("output must not contain class attributes:\n%s", out)
	}
}

func TestCodeBlockContent(t *testing.T) {
	md := "```go\npackage main\n\nfunc main() {}\n```"
	out := mustRender(t, md)
	if !strings.Contains(out, "package main") {
		t.Errorf("code content missing:\n%s", out)
	}
	if !strings.Contains(out, "func main() {}") {
		t.Errorf("code content missing:\n%s", out)
	}
	if !strings.Contains(out, "<pre") || !strings.Contains(out, "</code></pre>") {
		t.Errorf("code block tags missing:\n%s", out)
	}
}

func TestListNoDuplication(t *testing.T) {
	md := "- 项目一\n- 项目二\n  - 嵌套\n"
	out := mustRender(t, md)
	if count := strings.Count(out, "项目一"); count != 1 {
		t.Errorf("list item text duplicated (%d occurrences):\n%s", count, out)
	}
	if count := strings.Count(out, "嵌套"); count != 1 {
		t.Errorf("nested item text duplicated (%d occurrences):\n%s", count, out)
	}
	if !strings.Contains(out, "<ul style=") {
		t.Errorf("ul missing:\n%s", out)
	}
}

func TestOrderedList(t *testing.T) {
	out := mustRender(t, "1. 第一步\n2. 第二步\n")
	if !strings.Contains(out, "<ol style=") || !strings.Contains(out, "</ol>") {
		t.Errorf("ol missing:\n%s", out)
	}
	if !strings.Contains(out, "第一步") || !strings.Contains(out, "第二步") {
		t.Errorf("ordered items missing:\n%s", out)
	}
}

func TestTableHeaderAndAlignment(t *testing.T) {
	md := "| 左 | 中 | 右 |\n|:---|:--:|---:|\n| a | b | c |\n"
	out := mustRender(t, md)
	if !strings.Contains(out, "<thead>") || !strings.Contains(out, "</thead>") {
		t.Errorf("thead missing:\n%s", out)
	}
	if !strings.Contains(out, "<th style=\"") {
		t.Errorf("header cells should use th:\n%s", out)
	}
	if !strings.Contains(out, "text-align:center;") {
		t.Errorf("center alignment missing:\n%s", out)
	}
	if !strings.Contains(out, "text-align:right;") {
		t.Errorf("right alignment missing:\n%s", out)
	}
}

func TestBlockquote(t *testing.T) {
	out := mustRender(t, "> 引用内容\n")
	if !strings.Contains(out, "<blockquote style=") || !strings.Contains(out, "</blockquote>") {
		t.Errorf("blockquote missing:\n%s", out)
	}
	if !strings.Contains(out, "引用内容") {
		t.Errorf("quote text missing:\n%s", out)
	}
}

func TestHTMLEscaping(t *testing.T) {
	out := mustRender(t, "<script>alert(1)</script> & test\n")
	if strings.Contains(out, "<script>") {
		t.Errorf("raw HTML must be escaped:\n%s", out)
	}
	if !strings.Contains(out, "&lt;script&gt;") {
		t.Errorf("escaped output missing:\n%s", out)
	}
}

func TestThematicBreak(t *testing.T) {
	out := mustRender(t, "上\n\n---\n\n下\n")
	if !strings.Contains(out, "<hr style=") {
		t.Errorf("hr missing:\n%s", out)
	}
}

func TestImage(t *testing.T) {
	out := mustRender(t, "![说明](https://x.com/i.png)\n")
	if !strings.Contains(out, `<img src="https://x.com/i.png"`) {
		t.Errorf("img missing:\n%s", out)
	}
	if !strings.Contains(out, "max-width:100%") {
		t.Errorf("img style missing:\n%s", out)
	}
}

func TestStandaloneDocument(t *testing.T) {
	out, err := Render([]byte("# 标题\n"), DefaultStyle(), true)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{"<!DOCTYPE html>", "<html>", "<head>", "<body", "<h1", "</html>", "copyHtml", "textarea"} {
		if !strings.Contains(s, want) {
			t.Errorf("standalone doc missing %q", want)
		}
	}
}

func TestCustomStyle(t *testing.T) {
	style := Style{FontSize: 20, BodyColor: "#222222", LinkColor: "#ff0000"}
	out, err := Render([]byte("文字[链](https://x.com)\n"), style, false)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.Contains(s, "font-size:20px") {
		t.Errorf("custom font size missing:\n%s", s)
	}
	if !strings.Contains(s, "color:#222222") {
		t.Errorf("custom body color missing:\n%s", s)
	}
	if !strings.Contains(s, "color:#ff0000") {
		t.Errorf("custom link color missing:\n%s", s)
	}
}

func TestChineseContent(t *testing.T) {
	md := "# 中文标题\n\n这是一段中文内容，包含**粗体中文**和`代码`。\n"
	out := mustRender(t, md)
	for _, want := range []string{"中文标题", "粗体中文", "一段中文内容"} {
		if !strings.Contains(out, want) {
			t.Errorf("Chinese content missing %q:\n%s", want, out)
		}
	}
}

func TestEmptyInput(t *testing.T) {
	out := mustRender(t, "")
	if out != "" {
		t.Errorf("empty input should produce empty output, got %q", out)
	}
}
