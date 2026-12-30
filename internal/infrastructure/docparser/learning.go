package docparser

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"learnmind/internal/utils/textencoding"
	"strings"
)

// Pages keeps the PDF.js file-page order, including blank pages. Other formats
// use a single text stream and stable paragraph numbers.
func Pages(format string, source []byte, pdfText string) ([]string, error) {
	switch format {
	case "md", "txt":
		if bytes.IndexByte(source, 0) >= 0 && !bytes.HasPrefix(source, []byte{255, 254}) && !bytes.HasPrefix(source, []byte{254, 255}) || bytes.HasPrefix(source, []byte("%PDF")) || bytes.HasPrefix(source, []byte("PK\003\004")) {
			return nil, errors.New("文件内容与文本格式不符")
		}
		return []string{string(textencoding.Decode(source))}, nil
	case "docx":
		archive, e := zip.NewReader(bytes.NewReader(source), int64(len(source)))
		if e != nil {
			return nil, errors.New("Word 文档已损坏或受密码保护")
		}
		for _, entry := range archive.File {
			if entry.Name == "word/document.xml" {
				data, e := readZipEntryCapped(entry, 32<<20)
				if e != nil {
					break
				}
				var b strings.Builder
				inCell := false
				reader := xml.NewDecoder(bytes.NewReader(data))
				for {
					tok, e := reader.Token()
					if e == io.EOF {
						return []string{b.String()}, nil
					}
					if e != nil {
						return nil, errors.New("Word 正文损坏")
					}
					switch v := tok.(type) {
					case xml.StartElement:
						switch v.Name.Local {
						case "t":
							var text string
							if reader.DecodeElement(&text, &v) != nil {
								return nil, errors.New("段落损坏")
							}
							b.WriteString(text)
						case "tc":
							inCell = true
						case "tab":
							b.WriteString("\t")
						case "br":
							b.WriteString("\n")
						case "pStyle":
							for _, a := range v.Attr {
								if strings.HasPrefix(strings.ToLower(a.Value), "heading") {
									level := 1
									for _, d := range a.Value {
										if d >= '1' && d <= '6' {
											level = int(d - '0')
										}
									}
									b.WriteString(strings.Repeat("#", level) + " ")
								}
							}
						}
					case xml.EndElement:
						switch v.Name.Local {
						case "p":
							if inCell {
								b.WriteString(" ")
							} else {
								b.WriteString("\n")
							}
						case "tr":
							b.WriteString("\n")
						case "tc":
							inCell = false
							b.WriteString(" | ")
						}
					}
				}
			}
		}
		return nil, errors.New("无法读取 Word 正文，请检查文件")
	case "pdf":
		if !bytes.HasPrefix(source, []byte("%PDF-")) {
			return nil, errors.New("PDF 文件损坏")
		}
		var pages []string
		if json.Unmarshal([]byte(pdfText), &pages) != nil || len(pages) > 5000 {
			return nil, errors.New("PDF 文本解析失败，请解除密码或重新上传")
		}
		return pages, nil
	}
	return nil, errors.New("不支持该格式")
}
