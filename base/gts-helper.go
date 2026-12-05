package base

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// NewEmptyGTS return an empty GTS
func NewEmptyGTS() *GTS {
	return &GTS{
		ClassName:    "",
		Labels:       Labels{},
		Attributes:   Attributes{},
		LastActivity: 0,
		Values:       [][]any{},
	}
}

// NewGTS return a nammed GTS
func NewGTS(className string) *GTS {
	return &GTS{
		ClassName:    className,
		Labels:       Labels{},
		Attributes:   Attributes{},
		LastActivity: 0,
		Values:       [][]any{},
	}
}

// NewGTSWithLabels return a nammed and labelized GTS
func NewGTSWithLabels(className string, labels Labels) *GTS {
	return &GTS{
		ClassName:    className,
		Labels:       labels,
		Attributes:   Attributes{},
		LastActivity: 0,
		Values:       [][]any{},
	}
}

// ParseGTSFromString parse an unique sensision format line into a new GTS
func ParseGTSFromString(sensisionLine string) (*GTS, error) {
	ts, lat, long, alt, c, l, a, v, err := parseSensisionLine(strings.TrimSpace(sensisionLine))
	if err != nil {
		return nil, err
	}
	gts := &GTS{
		ClassName:  c,
		Labels:     l,
		Attributes: a,
		Values:     [][]any{{ts, lat, long, alt, v}},
	}
	return gts, nil
}

// ParseGTSFromBytes parse sensision format into a new GTS
func ParseGTSFromBytes(in []byte) (*GTS, error) {
	return ParseGTSFromString(string(in))
}

// ParseGTSArrayFromString parse sensision format into a new GTS array
func ParseGTSArrayFromString(in string) (GTSList, error) {
	gtss := GTSList{}
	for _, sensisionLine := range strings.Split(in, "\n") {
		gts, err := ParseGTSFromString(sensisionLine)
		if err != nil {
			return nil, err
		}
		gtss = append(gtss, gts)
	}
	return gtss, nil
}

// ParseGTSArrayFromBytes parse sensision format into a new GTS array
func ParseGTSArrayFromBytes(in []byte) (GTSList, error) {
	return ParseGTSArrayFromString(string(in))
}

func parseSensisionLine(in string) (int64, float64, float64, float64, string, Labels, Attributes, any, error) {
	var err error
	var v any
	v = 0
	ts := int64(time.Now().Nanosecond()) / 1000
	lat := float64(0)
	long := float64(0)
	alt := float64(0)
	c := ""
	l := Labels{}
	a := Attributes{}

	// 469756475/5496:54965/5496757 test{l=v,ufgsdg=vfivuvf}{a=b} 57486847
	g := strings.Split(in, " ")
	if len(g) < 3 {
		err = errors.New("Cannot parse datapoint: " + in)
		return ts, lat, long, alt, c, l, a, v, err
	}

	ctx := strings.Split(g[0], "/")
	if len(ctx) != 3 {
		err = errors.New("cannot parse datapoint: " + in)
		return ts, lat, long, alt, c, l, a, v, err
	}

	if ctx[0] == "" {
		err = errors.New("no timestamp provided")
		return ts, lat, long, alt, c, l, a, v, err
	}
	ts, err = strconv.ParseInt(ctx[0], 10, 64)
	if err != nil {
		err = errors.New("cannot parse " + ctx[0] + " as valid timestamp")
		return ts, lat, long, alt, c, l, a, v, err
	}

	if ctx[2] != "" {
		alt, err = strconv.ParseFloat(ctx[2], 64)
		if err != nil {
			err = errors.New("cannot parse " + ctx[0] + " as valid altitude")
			return ts, lat, long, alt, c, l, a, v, err
		}
	}

	if ctx[1] != "" {
		latlong := strings.Split(ctx[1], ":")
		if len(latlong) != 2 {
			err = errors.New("cannot parse " + ctx[1] + " as valid latitude:longitude")
			return ts, lat, long, alt, c, l, a, v, err
		}

		lat, err = strconv.ParseFloat(latlong[0], 64)
		if err != nil {
			err = errors.New("cannot parse " + ctx[0] + " as valid latitude")
			return ts, lat, long, alt, c, l, a, v, err
		}

		long, err = strconv.ParseFloat(latlong[1], 64)
		if err != nil {
			err = errors.New("cannot parse " + ctx[0] + " as valid latitude")
			return ts, lat, long, alt, c, l, a, v, err
		}
	}

	// g[1] = test{l=v,ufgsdg=vfivuvf}{a=b}
	classLabelsAttributes := strings.SplitN(g[1], "{", 2)
	// test l=v,ufgsdg=vfivuvf}{a=b}
	// test l=v,ufgsdg=vfivuvf}
	// test }
	//fmt.Println(fmt.Sprintf("%+v", classLabelsAttributes))
	if len(classLabelsAttributes) != 2 {
		err = errors.New("cannot parse " + g[1] + " as valid class + labels + attributes")
		return ts, lat, long, alt, c, l, a, v, err
	}

	c, err = unescape(classLabelsAttributes[0])
	if err != nil {
		err = errors.New("cannot decode class " + classLabelsAttributes[0])
		return ts, lat, long, alt, c, l, a, v, err
	}
	classLabelsAttributes[1] = strings.TrimSuffix(classLabelsAttributes[1], "}")

	// contains labels
	if classLabelsAttributes[1] != "" {
		if strings.Contains(classLabelsAttributes[1], "}{") {
			//TODO: handle attributes
			classLabelsAttributes[1] = strings.Split(classLabelsAttributes[1], "}{")[0]
		}
		// attributes cleaned

		labelsValue := strings.Split(classLabelsAttributes[1], ",")
		for _, labelPair := range labelsValue {
			keyVal := strings.Split(labelPair, "=")
			if len(keyVal) != 2 {
				err = errors.New("cannot parse " + labelPair + " as valid key and value label")
				return ts, lat, long, alt, c, l, a, v, err
			}
			key, kErr := unescape(keyVal[0])
			val, vErr := unescape(keyVal[1])
			if kErr != nil || vErr != nil {
				err = errors.New("cannot decode label " + labelPair)
				return ts, lat, long, alt, c, l, a, v, err
			}
			l[key] = val
		}
	}

	vStr := strings.Join(g[2:], " ")
	quoted := len(vStr) >= 2 && vStr[0] == '\'' && vStr[len(vStr)-1] == '\''
	vStr = strings.Trim(vStr, "'")

	if len(vStr) == 0 {
		err = errors.New("cannot parse " + strings.Join(g[2:], " ") + " as valid value")
		return ts, lat, long, alt, c, l, a, v, err
	}

	var vInt int
	vInt, err = strconv.Atoi(vStr)
	if err == nil {
		v = vInt
	} else if vInt, err := strconv.ParseInt(vStr, 10, 64); err == nil {
		v = vInt
	} else if quoted {
		s, uErr := unescape(vStr)
		if uErr != nil {
			err = errors.New("cannot decode string value " + vStr)
			return ts, lat, long, alt, c, l, a, v, err
		}
		v = s
	} else {
		v = vStr
	}

	return ts, lat, long, alt, c, l, a, v, nil
}

// SensisionSelector return the GTS selector (class + labels (+ attributes) )
func (gts *GTS) SensisionSelector(withAttributes bool) string {
	s := gts.ClassName + formatLabels(gts.Labels)
	if withAttributes {
		s += formatAttributes(gts.Attributes)
	}
	return s
}

// SensisionSelectors return the GTSList selectors (class + labels (+ attributes) )
func (gtsList GTSList) SensisionSelectors(withAttributes bool) string {
	var b strings.Builder
	for _, gts := range gtsList {
		b.WriteString(gts.SensisionSelector(withAttributes))
		b.WriteByte('\n')
	}
	return b.String()
}

// Sensision return the sensision format of the GTS
func (gts *GTS) Sensision() string {
	var b strings.Builder
	gts.writeSensision(&b)
	return b.String()
}

// writeSensision appends one input format line per datapoint to b.
func (gts *GTS) writeSensision(b *strings.Builder) {
	static := escapeName(gts.ClassName) + formatExactPairs(gts.Labels)

	for _, dps := range gts.Values {
		l := len(dps)
		if l == 0 {
			continue
		}

		if l >= 2 {
			fmt.Fprint(b, dps[0])
		}
		b.WriteByte('/')
		if l >= 4 {
			fmt.Fprint(b, dps[1])
			b.WriteByte(':')
			fmt.Fprint(b, dps[2])
		}
		b.WriteByte('/')
		if l == 5 {
			fmt.Fprint(b, dps[3])
		}
		b.WriteByte(' ')
		b.WriteString(static)
		b.WriteByte(' ')
		b.WriteString(getVal(dps[l-1]))
		b.WriteByte('\n')
	}
}

// Sensision return the sensision format of all GTS
func (gtsList GTSList) Sensision() string {
	var b strings.Builder
	for _, gts := range gtsList {
		gts.writeSensision(&b)
		b.WriteByte('\n')
	}
	return b.String()
}

func getVal(i any) string {
	switch n := i.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", n)
	case float32:
		return formatDouble(float64(n), 32)
	case float64:
		return formatDouble(n, 64)
	case string:
		return "'" + escapeString(n) + "'"
	case fmt.Stringer:
		return "'" + escapeString(n.String()) + "'"
	default:
		return "'" + escapeString(fmt.Sprint(n)) + "'"
	}
}

// formatDouble writes a float so that Warp 10 always reads a DOUBLE: "%g"
// writes 100.0 as "100", which Warp 10 stores as a LONG, so a GTS would switch
// type between points. NaN and infinities use Java's spelling.
func formatDouble(f float64, bitSize int) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	}

	s := strconv.FormatFloat(f, 'g', -1, bitSize)
	if !strings.ContainsAny(s, ".eE") {
		s += ".0"
	}

	return s
}

func formatLabels(labels Labels) string {
	s := "{"
	if len(labels) > 0 {
		pairs := []string{}
		for k, v := range labels {
			if !strings.HasPrefix(v, "=") && !strings.HasPrefix(v, "~") {
				v = "=" + v
			}

			pairs = append(pairs, k+v)
		}

		sort.Strings(pairs)
		s += strings.Join(pairs, ",")
	}
	return s + "}"
}

// formatExactPairs writes percent-encoded key=value pairs as stored, for
// update and meta payloads: unlike selectors, a value starting with '=' or '~'
// is data, not an operator.
func formatExactPairs(pairs map[string]string) string {
	keys := make([]string, 0, len(pairs))
	for k := range pairs {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}

		b.WriteString(escapeName(k))
		b.WriteByte('=')
		b.WriteString(escapeName(pairs[k]))
	}
	b.WriteByte('}')

	return b.String()
}

// metaLines returns the /meta payload: one class{labels}{attributes} line per GTS.
func (gtsList GTSList) metaLines() string {
	var b strings.Builder
	for _, gts := range gtsList {
		b.WriteString(escapeName(gts.ClassName))
		b.WriteString(formatExactPairs(gts.Labels))
		b.WriteString(formatExactPairs(gts.Attributes))
		b.WriteByte('\n')
	}

	return b.String()
}

func formatAttributes(attrs Attributes) string {
	s := "{"
	if attrs != nil {
		pairs := []string{}
		for k, v := range attrs {
			if !strings.HasPrefix(v, "=") && !strings.HasPrefix(v, "~") {
				v = "=" + v
			}

			pairs = append(pairs, k+v)
		}

		sort.Strings(pairs)
		s += strings.Join(pairs, ",")
	}
	s += "}"
	return s
}
