package asana

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
)

type asanaRenderer struct{}

func (r *asanaRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindParagraph, r.renderParagraph)
	reg.Register(ast.KindHeading, r.renderHeading)
	reg.Register(ast.KindImage, r.renderImage)
	reg.Register(ast.KindFencedCodeBlock, r.renderCodeBlock)
	reg.Register(ast.KindCodeBlock, r.renderCodeBlock)
	reg.Register(ast.KindText, r.renderText)

	// Lists without stray newlines between container tags
	reg.Register(ast.KindList, r.renderList)
	reg.Register(ast.KindListItem, r.renderListItem)

	// Asana-compatible tables (<table>, <tr>, <td> only)
	reg.Register(east.KindTable, r.renderTable)
	reg.Register(east.KindTableHeader, r.renderTableRow)
	reg.Register(east.KindTableRow, r.renderTableRow)
	reg.Register(east.KindTableCell, r.renderTableCell)
}

// Replace <p> with newlines, avoiding stray blank lines inside <li>
func (r *asanaRenderer) renderParagraph(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		return ast.WalkContinue, nil
	}

	if n.Parent() != nil && n.Parent().Kind() == ast.KindListItem {
		// Only add a single newline if another text/paragraph block follows inside the same <li>
		if next := n.NextSibling(); next != nil && next.Kind() != ast.KindList {
			_, _ = w.WriteString("\n")
		}
		return ast.WalkContinue, nil
	}

	if n.NextSibling() != nil {
		_, _ = w.WriteString("\n\n")
	}
	return ast.WalkContinue, nil
}

// Clamp h3-h6 to h2
func (r *asanaRenderer) renderHeading(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	heading := n.(*ast.Heading)
	level := heading.Level
	if level > 2 {
		level = 2
	}
	if entering {
		_, _ = fmt.Fprintf(w, "<h%d>", level)
	} else {
		_, _ = fmt.Fprintf(w, "</h%d>\n", level)
	}
	return ast.WalkContinue, nil
}

// Convert unsupported <img> tags into links
func (r *asanaRenderer) renderImage(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	img := n.(*ast.Image)
	_, _ = fmt.Fprintf(w, `<a href="%s">%s</a>`, util.EscapeHTML(img.Destination), util.EscapeHTML(img.Text(source)))
	return ast.WalkSkipChildren, nil
}

// Emit plain <pre>...</pre> without <code class="language-...">
func (r *asanaRenderer) renderCodeBlock(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		_, _ = w.WriteString("</pre>\n")
		return ast.WalkContinue, nil
	}
	_, _ = w.WriteString("<pre>")
	lines := n.Lines()
	for i := 0; i < lines.Len(); i++ {
		line := lines.At(i)
		_, _ = w.Write(util.EscapeHTML(line.Value(source)))
	}
	return ast.WalkContinue, nil
}

// Replace <br /> with \n for hard line breaks
func (r *asanaRenderer) renderText(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	t := n.(*ast.Text)
	_, _ = w.Write(util.EscapeHTML(t.Segment.Value(source)))

	if t.HardLineBreak() {
		_, _ = w.WriteString("\n")
	} else if t.SoftLineBreak() {
		// Asana renders \n as a visible line break.
		// Use " " for standard Markdown wrapping, or "\n" to preserve single newlines.
		_, _ = w.WriteString(" ")
	}
	return ast.WalkContinue, nil
}

func (r *asanaRenderer) renderList(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	list := n.(*ast.List)
	tag := "ul"
	if list.IsOrdered() {
		tag = "ol"
	}
	if entering {
		_, _ = fmt.Fprintf(w, "<%s>", tag)
	} else {
		_, _ = fmt.Fprintf(w, "</%s>", tag)
		if n.Parent() == nil || n.Parent().Kind() != ast.KindListItem {
			_, _ = w.WriteString("\n")
		}
	}
	return ast.WalkContinue, nil
}

func (r *asanaRenderer) renderListItem(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.WriteString("<li>")
	} else {
		_, _ = w.WriteString("</li>")
	}
	return ast.WalkContinue, nil
}

func (r *asanaRenderer) renderTable(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.WriteString("<table>")
	} else {
		_, _ = w.WriteString("</table>\n")
	}
	return ast.WalkContinue, nil
}

func (r *asanaRenderer) renderTableRow(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.WriteString("<tr>")
	} else {
		_, _ = w.WriteString("</tr>")
	}
	return ast.WalkContinue, nil
}

func (r *asanaRenderer) renderTableCell(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	isHeader := n.Parent() != nil && n.Parent().Kind() == east.KindTableHeader
	if entering {
		if isHeader {
			_, _ = w.WriteString("<td><strong>")
		} else {
			_, _ = w.WriteString("<td>")
		}
	} else {
		if isHeader {
			_, _ = w.WriteString("</strong></td>")
		} else {
			_, _ = w.WriteString("</td>")
		}
	}
	return ast.WalkContinue, nil
}

func MarkdownToAsanaHTML(md []byte) (string, error) {
	gm := goldmark.New(
		goldmark.WithExtensions(extension.Strikethrough, extension.Table),
		goldmark.WithRendererOptions(
			html.WithXHTML(),
			renderer.WithNodeRenderers(util.Prioritized(&asanaRenderer{}, 100)),
		),
	)

	var buf bytes.Buffer
	if err := gm.Convert(md, &buf); err != nil {
		return "", err
	}

	return "<body>" + strings.TrimSpace(buf.String()) + "</body>", nil
}
