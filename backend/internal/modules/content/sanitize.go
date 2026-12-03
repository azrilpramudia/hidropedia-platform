package content

import (
	"bytes"
	"errors"
	"fmt"
	"html"
	"io"
	"net/url"
	"strings"

	xhtml "golang.org/x/net/html"
)

var allowedElements = map[string]bool{"p": true, "br": true, "hr": true, "h2": true, "h3": true, "h4": true, "ul": true, "ol": true, "li": true, "strong": true, "em": true, "b": true, "i": true, "blockquote": true, "a": true, "code": true, "pre": true}

func sanitizeHTML(source string) (string, error) {
	parser := xhtml.NewTokenizer(strings.NewReader(source))
	var output bytes.Buffer
	for {
		kind := parser.Next()
		switch kind {
		case xhtml.ErrorToken:
			if errors.Is(parser.Err(), io.EOF) {
				return output.String(), nil
			}
			return "", fmt.Errorf("parse article content: %w", parser.Err())
		case xhtml.TextToken:
			output.WriteString(html.EscapeString(string(parser.Text())))
		case xhtml.StartTagToken, xhtml.SelfClosingTagToken:
			token := parser.Token()
			tag := strings.ToLower(token.Data)
			if !allowedElements[tag] {
				continue
			}
			output.WriteByte('<')
			output.WriteString(tag)
			if tag == "a" {
				for _, attribute := range token.Attr {
					key := strings.ToLower(attribute.Key)
					value := strings.TrimSpace(attribute.Val)
					if (key == "href" && safeHref(value)) || key == "title" {
						output.WriteByte(' ')
						output.WriteString(key)
						output.WriteString(`="`)
						output.WriteString(html.EscapeString(value))
						output.WriteByte('"')
					}
				}
				output.WriteString(` rel="nofollow noopener noreferrer"`)
			}
			output.WriteByte('>')
		case xhtml.EndTagToken:
			token := parser.Token()
			tag := strings.ToLower(token.Data)
			if allowedElements[tag] && tag != "br" && tag != "hr" {
				output.WriteString("</" + tag + ">")
			}
		}
	}
}

func safeHref(value string) bool {
	if value == "" || strings.ContainsAny(value, "\\\r\n\t") || strings.HasPrefix(value, "//") {
		return false
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}
	if parsed.Scheme == "" {
		return true
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https" || parsed.Scheme == "mailto"
}
