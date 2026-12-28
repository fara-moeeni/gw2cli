package templates

import (
	"fmt"
	"io"
	"strings"
)

type Renderer interface {
	Render(io.Writer, Document) error
}

type markdownRenderer struct{}
type notionRenderer struct{}

func NewRenderer(format string) (Renderer, error) {
	switch format {
	case "markdown":
		return markdownRenderer{}, nil
	case "notion":
		return notionRenderer{}, nil
	default:
		return nil, fmt.Errorf("unknown format %q (expected markdown or notion)", format)
	}
}

func (markdownRenderer) Render(w io.Writer, doc Document) error {
	return renderDocument(w, doc, func(code string) string { return "`" + code + "`" })
}

func (notionRenderer) Render(w io.Writer, doc Document) error {
	return renderDocument(w, doc, func(code string) string { return "```\n" + code + "\n```" })
}

func renderDocument(w io.Writer, doc Document, codeBlock func(string) string) error {
	var out strings.Builder
	fmt.Fprintf(&out, "# %s\n", escapeText(doc.Title))
	inSection := false
	for _, block := range doc.Blocks {
		out.WriteByte('\n')
		if block.Heading != "" {
			level := "##"
			if block.Table != nil || len(block.Lines) != 0 {
				if inSection {
					level = "###"
				}
			} else {
				inSection = true
			}
			fmt.Fprintf(&out, "%s %s\n", level, escapeText(block.Heading))
			if block.Table != nil || len(block.Lines) != 0 {
				out.WriteByte('\n')
			}
		}
		if len(block.Table) > 0 {
			for i, row := range block.Table {
				for _, c := range row {
					value := escapeText(dashIfEmpty(c.Text))
					if c.Code {
						value = "`" + c.Text + "`"
					}
					fmt.Fprintf(&out, "| %s ", value)
				}
				out.WriteString("|\n")
				if i == 0 {
					out.WriteString(strings.Repeat("| --- ", len(row)) + "|\n")
				}
			}
		}
		for _, line := range block.Lines {
			fmt.Fprintf(&out, "- %s\n", escapeText(line))
		}
		if block.Code != "" {
			fmt.Fprintln(&out, codeBlock(block.Code))
		}
	}
	_, err := io.WriteString(w, out.String())
	return err
}

var textEscaper = strings.NewReplacer(
	"\r\n", " ", "\r", " ", "\n", " ", "\\", "\\\\", "|", "\\|", "`", "\\`",
	"*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]", "<", "&lt;", ">", "&gt;", "&", "&amp;",
)

func escapeText(s string) string {
	return textEscaper.Replace(s)
}
