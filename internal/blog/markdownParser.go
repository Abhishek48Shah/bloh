package blog

import (
	"bufio"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

var EmptyPayloadErr = errors.New("data must be provided")
var unOrderListSymbol = []string{"+", "-", "*"}

type MarkdownParser struct {
	Title   string
	Content string
}

func NewMarkdownParser() *MarkdownParser {
	return &MarkdownParser{}
}
func handleHeading(line string) string {

	if line == "" || !strings.HasPrefix(line, "#") {
		return ""
	}
	count := len(line) - len(strings.TrimLeft(line, "#"))
	if count > 6 {
		return ""
	}
	if len(line) > count && line[count] != ' ' && line[count] != '\t' {
		return ""
	}
	line = handleInlineStyle(strings.TrimSpace(strings.TrimLeft(line, "#")))
	return fmt.Sprintf("<h%d>%s</h%d>", count, line, count)
}
func handleBoldStyle(line string) string {

	if line == "" || !strings.Contains(line, "**") {
		return line
	}
	start := strings.Index(line, "**")
	end := strings.Index(line[start+2:], "**")
	if end == -1 {
		return line
	}
	end += start + 2
	before := line[:start]
	bold := line[start+2 : end]
	after := line[end+2:]
	return before + "<strong>" + bold + "</strong>" + handleBoldStyle(after)
}
func handleItalicStyle(line string) string {
	if line == "" || !strings.Contains(line, "*") {
		return line
	}
	start := strings.Index(line, "*")
	end := strings.Index(line[start+1:], "*")
	if end == -1 {
		return line
	}
	end += start + 1
	before := line[:start]
	bold := line[start+1 : end]
	after := line[end+1:]
	return before + "<i>" + bold + "</i>" + handleItalicStyle(after)
}
func handleInlineStyle(line string) string {

	return handleItalicStyle(handleBoldStyle(line))
}
func isUnOrderList(line string) bool {
	symbol := strings.Split(line, " ")[0]
	if line == "" || !slices.Contains(unOrderListSymbol, symbol) {
		return false
	}
	return true
}
func isOrderList(line string) bool {
	if line == "" {
		return false
	}
	value := strings.Split(line, " ")[0]
	_, err := strconv.Atoi(value)
	if err != nil {
		return false
	}
	return true
}
func Parse(blog *Blog) (*MarkdownParser, error) {
	if blog.Title == "" && blog.Content == "" {
		return nil, EmptyPayloadErr
	}
	doc := MarkdownParser{}
	doc.Title = handleHeading(blog.Title)
	reader := strings.NewReader(blog.Content)
	scanner := bufio.NewScanner(reader)
	var temp string
	stack := struct {
		sp    int
		value []string
	}{sp: -1, value: make([]string, 0)}
	isParagraphSet := false
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case line == "":
			if stack.sp == -1 && !isParagraphSet {
				continue
			}
			if stack.sp == -1 && isParagraphSet {
				temp += "</p><br>"
				isParagraphSet = false
			}
			for stack.sp != -1 {
				temp += stack.value[stack.sp]
				stack.value = stack.value[:stack.sp]
				stack.sp--
			}
			doc.Content += temp
		case strings.HasPrefix(line, "#"):
			doc.Content += handleHeading(line)
		case isUnOrderList(line):
			if stack.sp == -1 {
				stack.sp += 1
				stack.value = append(stack.value, "</ul><br>")
				temp += "<ul>"
			}
			line = handleInlineStyle(line)
			line = strings.TrimSpace(strings.TrimLeft(line, strings.Split(line, " ")[0]))
			temp += "<li>" + line + "</li>"
		case isOrderList(line):
			if stack.sp == -1 {
				stack.sp += 1
				stack.value = append(stack.value, "</ol><br>")
				temp += "<ol>"
			}
			line = handleInlineStyle(line)
			line = strings.TrimSpace(strings.TrimLeft(line, strings.Split(line, " ")[0]))
			temp += "<li>" + line + "</li>"

		default:
			if !isParagraphSet {
				temp += "<p>"
				isParagraphSet = true
			}
			line = handleInlineStyle(line)
			temp += line
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, nil
	}
	return &doc, nil
}
