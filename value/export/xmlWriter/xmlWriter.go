package xmlWriter

import (
	"bytes"
	"html/template"
	"log"
)

func New() *XMLWriter {
	return NewWithBuffer(new(bytes.Buffer))
}

func NewWithBuffer(b *bytes.Buffer) *XMLWriter {
	return &XMLWriter{b: b, depth: -1}
}

type XMLWriter struct {
	b           *bytes.Buffer
	open        []string
	depth       int
	inLine      bool
	tagIsOpen   bool
	avoidShort  bool
	prettyPrint bool
}

// AvoidShort sets the XMLWriter to avoid using short tags (e.g., <tag/>).
// When this option is enabled, the XMLWriter will always use full tags (e.g., <tag></tag>).
// This can be useful for compatibility with certain XML parsers or when generating HTML.
func (w *XMLWriter) AvoidShort() *XMLWriter {
	w.avoidShort = true
	return w
}

// PrettyPrint sets the XMLWriter to pretty print the output with indentation and new lines.
// When this option is enabled, the XMLWriter will add indentation and new lines to make the output more readable.
// This can be useful for debugging or when generating XML for human consumption.
func (w *XMLWriter) PrettyPrint() *XMLWriter {
	w.prettyPrint = true
	return w
}

// Open opens a new XML tag with the given name and returns the XMLWriter for chaining.
// The tag will remain open so that attributes can be added to it.
// If a tag is already open, it will be closed before opening the new tag.
// If text is written to the buffer while a tag is open, the tag will be closed before writing the text.
func (w *XMLWriter) Open(tag string) *XMLWriter {
	w.checkOpenTag()
	w.newLine()
	w.depth++
	w.checkIndent()
	w.write("<")
	w.write(tag)
	w.open = append(w.open, tag)
	w.tagIsOpen = true
	w.inLine = true
	return w
}

// OpenInLine opens a new XML tag with the given name and returns the XMLWriter for chaining.
// In contrast to Open, OpenInLine does not add a new line or indentation before the tag.
func (w *XMLWriter) OpenInLine(tag string) *XMLWriter {
	w.checkOpenTag()
	w.write("<")
	w.write(tag)
	w.open = append(w.open, tag)
	w.tagIsOpen = true
	w.inLine = true
	return w
}

// Attr adds an attribute to the currently open XML tag and returns the XMLWriter for chaining.
// if no tag is open, it logs a warning message and does not add the attribute.
func (w *XMLWriter) Attr(key, value string) *XMLWriter {
	if w.tagIsOpen {
		w.b.WriteString(" ")
		w.b.WriteString(key)
		w.b.WriteString("=\"")
		w.writeEscAttr(value)
		w.b.WriteString("\"")
	} else {
		log.Print("tag is not open")
	}
	return w
}

// Close closes the currently open XML tag and returns the XMLWriter for chaining.
func (w *XMLWriter) Close() *XMLWriter {
	if w.tagIsOpen && !w.avoidShort {
		w.b.WriteString("/>")
		w.tagIsOpen = false
		w.depth--
	} else {
		w.checkIndent()
		w.depth--
		w.write("</")
		w.write(w.open[len(w.open)-1])
		w.write(">")
	}
	w.open = w.open[:len(w.open)-1]
	w.newLine()
	return w
}

// CloseInLine closes the currently open XML tag and returns the XMLWriter for chaining.
// In contrast to Close, CloseInLine does not add a new line or indentation after the tag.
func (w *XMLWriter) CloseInLine() *XMLWriter {
	if w.tagIsOpen && !w.avoidShort {
		w.b.WriteString("/>")
		w.tagIsOpen = false
	} else {
		w.write("</")
		w.write(w.open[len(w.open)-1])
		w.write(">")
	}
	w.open = w.open[:len(w.open)-1]
	return w
}

// write writes a string to the buffer without escaping it.
// If a tag is open, it will be closed before writing the string.
func (w *XMLWriter) write(s string) {
	w.checkOpenTag()
	w.checkIndent()
	w.b.WriteString(s)
}

// Write writes a string to the buffer, escaping special characters for XML.
// If a tag is open, it will be closed before writing the string.
func (w *XMLWriter) Write(s string) *XMLWriter {
	w.checkOpenTag()
	w.checkIndent()
	w.writeEscText(s)
	return w
}

// WriteHTML writes a string to the buffer without escaping it.
// Use this only if you are sure that the string is safe to write as HTML.
// If a tag is open, it will be closed before writing the string.
func (w *XMLWriter) WriteHTML(s template.HTML) *XMLWriter {
	w.checkOpenTag()
	w.b.WriteString(string(s))
	return w
}

func (w *XMLWriter) writeEscText(s string) {
	for _, r := range s {
		switch r {
		case '<':
			w.b.WriteString("&lt;")
		case '>':
			w.b.WriteString("&gt;")
		case '&':
			w.b.WriteString("&amp;")
		default:
			w.b.WriteRune(r)
		}
	}
}

func (w *XMLWriter) writeEscAttr(s string) {
	for _, r := range s {
		switch r {
		case '"':
			w.b.WriteString("&quot;")
		case '<':
			w.b.WriteString("&lt;")
		case '>':
			w.b.WriteString("&gt;")
		case '&':
			w.b.WriteString("&amp;")
		default:
			w.b.WriteRune(r)
		}
	}
}

func (w *XMLWriter) checkIndent() {
	if !w.inLine {
		if w.prettyPrint {
			for i := 0; i < w.depth; i++ {
				w.b.WriteString("\t")
			}
		}
		w.inLine = true
	}
}

func (w *XMLWriter) newLine() {
	if w.inLine {
		if w.prettyPrint {
			w.b.WriteRune('\n')
		}
		w.inLine = false
	}
}

// String returns the contents of the buffer as a string.
func (w *XMLWriter) String() string {
	return w.b.String()
}

// Bytes returns the underlying byte slice of the buffer.
func (w *XMLWriter) Bytes() []byte {
	return w.b.Bytes()
}

func (w *XMLWriter) checkOpenTag() {
	if w.tagIsOpen {
		w.b.WriteRune('>')
		w.tagIsOpen = false
	}
}
