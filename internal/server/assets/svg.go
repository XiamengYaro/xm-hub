package assets

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
)

var forbiddenSVGElements = map[string]bool{
	"script":        true,
	"foreignobject": true,
	"iframe":        true,
	"object":        true,
	"embed":         true,
	"applet":        true,
	"audio":         true,
	"video":         true,
	"meta":          true,
	"link":          true,
}

// SanitizeSVG parses raw SVG XML and strips executable elements, event attributes, and dangerous URIs.
func SanitizeSVG(raw []byte) ([]byte, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, errors.New("empty svg payload")
	}

	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Strict = false

	var out bytes.Buffer
	enc := xml.NewEncoder(&out)

	skipDepth := 0
	inStyle := false
	hasSVGRoot := false

	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, errors.New("invalid svg xml")
		}

		if skipDepth > 0 {
			switch tok.(type) {
			case xml.StartElement:
				skipDepth++
			case xml.EndElement:
				skipDepth--
			}
			continue
		}

		switch t := tok.(type) {
		case xml.StartElement:
			local := strings.ToLower(t.Name.Local)
			if forbiddenSVGElements[local] {
				skipDepth = 1
				continue
			}
			if local == "svg" {
				hasSVGRoot = true
			}
			if local == "style" {
				inStyle = true
			}

			clean := xml.StartElement{
				Name: normalizeSVGName(t.Name),
				Attr: filterSVGAttrs(local, t.Attr),
			}
			if err := enc.EncodeToken(clean); err != nil {
				return nil, err
			}

		case xml.EndElement:
			local := strings.ToLower(t.Name.Local)
			if local == "style" {
				inStyle = false
			}
			if err := enc.EncodeToken(xml.EndElement{Name: normalizeSVGName(t.Name)}); err != nil {
				return nil, err
			}

		case xml.CharData:
			if inStyle {
				lower := strings.ToLower(string(t))
				if strings.Contains(lower, "@import") ||
					strings.Contains(lower, "expression(") ||
					strings.Contains(lower, "javascript:") ||
					strings.Contains(lower, "vbscript:") {
					continue
				}
			}
			if err := enc.EncodeToken(t.Copy()); err != nil {
				return nil, err
			}

		case xml.ProcInst, xml.Directive, xml.Comment:
			// Drop processing instructions, DOCTYPE directives (prevent XXE/entity tricks), and comments.
			continue
		}
	}

	if err := enc.Flush(); err != nil {
		return nil, err
	}
	if !hasSVGRoot {
		return nil, errors.New("missing root <svg> element")
	}
	return out.Bytes(), nil
}

func normalizeSVGName(name xml.Name) xml.Name {
	if name.Space == "http://www.w3.org/2000/svg" {
		return xml.Name{Local: name.Local}
	}
	return name
}

func filterSVGAttrs(elemLocal string, attrs []xml.Attr) []xml.Attr {
	out := make([]xml.Attr, 0, len(attrs))
	hasXMLNS := false
	for _, a := range attrs {
		attrLocal := strings.ToLower(strings.TrimSpace(a.Name.Local))
		if attrLocal == "" {
			continue
		}
		if strings.HasPrefix(attrLocal, "on") {
			continue
		}
		if attrLocal == "href" || attrLocal == "src" || attrLocal == "action" || attrLocal == "formaction" {
			if !isSafeSVGHref(a.Value) {
				continue
			}
		}
		// Keep xlink namespace clean
		if a.Name.Space == "http://www.w3.org/1999/xlink" {
			a.Name.Space = ""
			a.Name.Local = "xlink:" + a.Name.Local
		} else if a.Name.Space == "http://www.w3.org/2000/svg" || a.Name.Space == "xmlns" {
			if a.Name.Space == "xmlns" && a.Name.Local != "" {
				a.Name = xml.Name{Local: "xmlns:" + a.Name.Local}
			} else {
				a.Name.Space = ""
			}
		}
		if a.Name.Local == "xmlns" {
			hasXMLNS = true
		}
		out = append(out, a)
	}
	if elemLocal == "svg" && !hasXMLNS {
		out = append(out, xml.Attr{
			Name:  xml.Name{Local: "xmlns"},
			Value: "http://www.w3.org/2000/svg",
		})
	}
	return out
}

func isSafeSVGHref(raw string) bool {
	val := strings.ToLower(strings.TrimSpace(raw))
	if val == "" || strings.HasPrefix(val, "#") {
		return true
	}
	if strings.HasPrefix(val, "javascript:") || strings.HasPrefix(val, "vbscript:") {
		return false
	}
	if strings.HasPrefix(val, "data:") {
		return strings.HasPrefix(val, "data:image/png") ||
			strings.HasPrefix(val, "data:image/jpeg") ||
			strings.HasPrefix(val, "data:image/webp") ||
			strings.HasPrefix(val, "data:image/gif")
	}
	return true
}
