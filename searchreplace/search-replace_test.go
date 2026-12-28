package searchreplace

import (
	"bytes"
	"testing"
)

func BenchmarkFix(b *testing.B) {
	test := []byte(`s:0:\"https://automattic.com\";`)
	for i := 0; i < b.N; i++ {
		fix(&test)
	}
}

func BenchmarkNoReplaceOld(b *testing.B) {
	line := []byte("http://automattic.com")
	from := []byte("bananas")
	to := []byte("apples")
	for i := 0; i < b.N; i++ {
		replaceAndFix(&line, []*Replacement{
			{
				From: from,
				To:   to,
			},
		})
	}
}

func BenchmarkNoReplaceNew(b *testing.B) {
	line := []byte("http://automattic.com")
	from := []byte("bananas")
	to := []byte("apples")
	for i := 0; i < b.N; i++ {
		FixLine(&line, []*Replacement{
			{
				From: from,
				To:   to,
			},
		})
	}
}

func BenchmarkSimpleReplaceOld(b *testing.B) {
	line := []byte("http://automattic.com")
	from := []byte("http:")
	to := []byte("https:")
	for i := 0; i < b.N; i++ {
		replaceAndFix(&line, []*Replacement{
			{
				From: from,
				To:   to,
			},
		})
	}
}

func BenchmarkSimpleReplaceNew(b *testing.B) {
	line := []byte("http://automattic.com")
	from := []byte("http:")
	to := []byte("https:")
	for i := 0; i < b.N; i++ {
		FixLine(&line, []*Replacement{
			{
				From: from,
				To:   to,
			},
		})
	}
}

func BenchmarkSerializedReplaceOld(b *testing.B) {
	line := []byte(`s:0:\"http://automattic.com\";`)
	from := []byte("http://automattic.com")
	to := []byte("https://automattic.com")
	for i := 0; i < b.N; i++ {
		replaceAndFix(&line, []*Replacement{
			{
				From: from,
				To:   to,
			},
		})
	}
}

func BenchmarkSerializedReplaceNew(b *testing.B) {
	line := []byte(`s:0:\"http://automattic.com\";`)
	from := []byte("http://automattic.com")
	to := []byte("https://automattic.com")
	for i := 0; i < b.N; i++ {
		FixLine(&line, []*Replacement{
			{
				From: from,
				To:   to,
			},
		})
	}
}

func TestReplace(t *testing.T) {
	var tests = []struct {
		testName string
		in       []byte
		out      []byte
		from     []byte
		to       []byte
	}{
		{
			testName: "http to https",

			from: []byte("http://automattic.com"),
			to:   []byte("https://automattic.com"),

			in:  []byte(`s:21:\"http://automattic.com\";`),
			out: []byte(`s:22:\"https://automattic.com\";`),
		},
		{
			testName: "URL in SQL",

			from: []byte("http://automattic.com"),
			to:   []byte("https://automattic.com"),

			in:  []byte(`('s:21:\"http://automattic.com\";'),('s:21:\"http://automattic.com\";')`),
			out: []byte(`('s:22:\"https://automattic.com\";'),('s:22:\"https://automattic.com\";')`),
		},
		{
			testName: "only fix updated strings",

			from: []byte("http://automattic.com"),
			to:   []byte("https://automattic.com"),

			in:  []byte(`('s:21:\"http://automattic.com\";'),('s:21:\"https://a8c.com\";')`),
			out: []byte(`('s:22:\"https://automattic.com\";'),('s:21:\"https://a8c.com\";')`),
		},
		{
			testName: "malformed serialized string with close delimiter before ordinary text",

			from: []byte("http://automattic.com"),
			to:   []byte("https://automattic.com"),

			in:  []byte(`s:999:\"http://automattic.com\"; http://automattic.com`),
			out: []byte(`s:999:\"http://automattic.com\"; https://automattic.com`),
		},
		{
			testName: "malformed serialized string before delimiter-like ordinary text",

			from: []byte("http://automattic.com"),
			to:   []byte("https://automattic.com"),

			in:  []byte(`('s:999:\"broken'),('http://automattic.com\";'),('http://automattic.com')`),
			out: []byte(`('s:999:\"broken'),('http://automattic.com\";'),('https://automattic.com')`),
		},
		{
			testName: "malformed serialized string between valid serialized strings",

			from: []byte("http://automattic.com"),
			to:   []byte("https://automattic.com"),

			in:  []byte(`('s:21:\"http://automattic.com\";'),('s:999:\"http://automattic.com\";'),('s:21:\"http://automattic.com\";')`),
			out: []byte(`('s:22:\"https://automattic.com\";'),('s:999:\"http://automattic.com\";'),('s:22:\"https://automattic.com\";')`),
		},
		{
			testName: "unterminated malformed serialized candidate before valid serialized string",

			from: []byte("http://automattic.com"),
			to:   []byte("https://automattic.com"),

			in:  []byte(`s:999:\"http://automattic.com s:21:\"http://automattic.com\";`),
			out: []byte(`s:999:\"http://automattic.com s:22:\"https://automattic.com\";`),
		},
		{
			testName: "unterminated malformed serialized candidate before ordinary text",

			from: []byte("http://automattic.com"),
			to:   []byte("https://automattic.com"),

			in:  []byte(`s:999:\"http://automattic.com and then http://automattic.com`),
			out: []byte(`s:999:\"http://automattic.com and then http://automattic.com`),
		},
		{
			testName: "overflowing serialized length before valid serialized string",

			from: []byte("http://automattic.com"),
			to:   []byte("https://automattic.com"),

			in:  []byte(`s:999999999999999999999999999999:\"http://automattic.com s:21:\"http://automattic.com\";`),
			out: []byte(`s:999999999999999999999999999999:\"http://automattic.com s:22:\"https://automattic.com\";`),
		},
		{
			testName: "truncated escaped serialized prefix after ordinary text",

			from: []byte("http://automattic.com"),
			to:   []byte("https://automattic.com"),

			in:  []byte(`before http://automattic.com s:1:\"`),
			out: []byte(`before https://automattic.com s:1:\"`),
		},
		{
			testName: "malformed serialized content with zero length before ordinary text",

			from: []byte("http://automattic.com"),
			to:   []byte("https://automattic.com"),

			in:  []byte(`s:0:\"\\\"; http://automattic.com`),
			out: []byte(`s:0:\"\\\"; https://automattic.com`),
		},
		{
			testName: "serialized content ending with lone backslash before ordinary text",

			from: []byte("http://automattic.com"),
			to:   []byte("https://automattic.com"),

			in:  []byte(`s:1:\"\\"; http://automattic.com`),
			out: []byte(`s:1:\"\\"; https://automattic.com`),
		},
		{
			testName: "only fix updated strings with bad data in between",

			from: []byte("http://automattic.com"),
			to:   []byte("https://automattic.com"),

			in:  []byte(`('s:21:\"http://automattic.com\";'),('s:21:\"https://a8c.com\";'),('s:21:\"http://automattic.com\";')`),
			out: []byte(`('s:22:\"https://automattic.com\";'),('s:21:\"https://a8c.com\";'),('s:22:\"https://automattic.com\";')`),
		},
		{
			testName: "emoji from",

			from: []byte("http://🖖.com"),
			to:   []byte("https://spock.com"),

			in:  []byte(`s:15:\"http://🖖.com\";`),
			out: []byte(`s:17:\"https://spock.com\";`),
		},
		{
			testName: "emoji to",

			from: []byte("https://spock.com"),
			to:   []byte("http://🖖.com"),

			in:  []byte(`s:17:\"https://spock.com\";`),
			out: []byte(`s:15:\"http://🖖.com\";`),
		},
		{
			testName: "NULL character (\\0)",
			from:     []byte("EnvironmentObject"),
			to:       []byte("Yeehaw"),

			in:  []byte(`s:30:\"\0EnvironmentObject\0wp_site_url\";`),
			out: []byte(`s:19:\"\0Yeehaw\0wp_site_url\";`),
		},
		{
			testName: "search and replace with different lengths",

			from: []byte("hello"),
			to:   []byte("goodbye"),

			in:  []byte(`s:11:\"hello-world\";`),
			out: []byte(`s:13:\"goodbye-world\";`),
		},
		{
			testName: "serialized CSS",
			from:     []byte(`https://uss-enterprise.com`),
			to:       []byte(`https://ncc-1701-d.space`),
			in:       []byte(`a:2:{s:3:\"key\";s:5:\"value\";s:3:\"css\";s:208:\"body { color: #123456;\r\nborder-bottom: none; }\r\ndiv.bg { background: url('https://uss-enterprise.com/wp-content/uploads/main-bg.gif');\r\n  background-position: left center;\r\n    background-repeat: no-repeat; }\";}`),
			out:      []byte(`a:2:{s:3:\"key\";s:5:\"value\";s:3:\"css\";s:206:\"body { color: #123456;\r\nborder-bottom: none; }\r\ndiv.bg { background: url('https://ncc-1701-d.space/wp-content/uploads/main-bg.gif');\r\n  background-position: left center;\r\n    background-repeat: no-repeat; }\";}`),
		},
		{
			testName: "string encoded by both MySQL and PHP",

			from: []byte(`http:\\/\\/example\\.com`),
			to:   []byte(`http:\\/\\/example2\\.com`),
			in:   []byte(`s:37:\"\\s=\\shttp_get\\(\'http:\\/\\/example\\.com\";`),
			out:  []byte(`s:38:\"\\s=\\shttp_get\\(\'http:\\/\\/example2\\.com\";`),
		},
		{
			testName: "non-serial replacement trying to apply itself to serial replacement",

			from: []byte(`example`),
			to:   []byte(`example2`),
			in:   []byte(`('example'),('s:37:\"\\s=\\shttp_get\\(\'http:\\/\\/example\\.com\";')`),
			out:  []byte(`('example2'),('s:38:\"\\s=\\shttp_get\\(\'http:\\/\\/example2\\.com\";')`),
		},
		{
			testName: "lots of encoding",
			from:     []byte(`\\c\\d\\e`),
			to:       []byte(`\\x`),
			in:       []byte(`s:18:\"\\a\\b\\c\\d\\e\\f\\g\\h\";\";`),
			out:      []byte(`s:14:\"\\a\\b\\x\\f\\g\\h\";\";`),
		},
		{
			testName: "escaped delimiters",
			from:     []byte(`hello`),
			to:       []byte(`helloworld`),
			in:       []byte(`('s:34:\"\";\";\";\";\";\\\";\\\";\\\"; hello \\\\\";\\\\\";\";')`),
			out:      []byte(`('s:39:\"\";\";\";\";\";\\\";\\\";\\\"; helloworld \\\\\";\\\\\";\";')`),
		},
		{
			testName: "mydumper escaped delimiters",
			from:     []byte(`hello`),
			to:       []byte(`helloworld`),
			in:       []byte(`("s:34:\"\";\";\";\";\";\\\";\\\";\\\"; hello \\\\\";\\\\\";\";")`),
			out:      []byte(`("s:39:\"\";\";\";\";\";\\\";\\\";\\\"; helloworld \\\\\";\\\\\";\";")`),
		},
		{
			testName: "search and replace with different lengths",

			from: []byte("bbbbbbbbbb"),
			to:   []byte("ccccccccccccccc"),

			in:  []byte(`s:20:\"aaaaabbbbbbbbbbaaaaa\";`),
			out: []byte(`s:25:\"aaaaacccccccccccccccaaaaa\";`),
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			replaced := FixLine(&test.in, []*Replacement{
				{
					From: test.from,
					To:   test.to,
				},
			})

			if !bytes.Equal(*replaced, test.out) {
				t.Error("Expected:", string(test.out), "Actual:", string(*replaced))
			}
		})
	}
}

func TestFixLinePHPSerializePHPTInspiredCases(t *testing.T) {
	var tests = []struct {
		testName     string
		in           []byte
		out          []byte
		replacements []*Replacement
	}{
		{
			testName: "php serialize empty string",
			in:       []byte(`s:0:\"\";`),
			out:      []byte(`s:0:\"\";`),
			replacements: []*Replacement{
				{
					From: []byte("missing"),
					To:   []byte("unused"),
				},
			},
		},
		{
			testName: "php serialize simple string grows after replacement",
			in:       []byte(`s:3:\"cat\";`),
			out:      []byte(`s:6:\"kitten\";`),
			replacements: []*Replacement{
				{
					From: []byte("cat"),
					To:   []byte("kitten"),
				},
			},
		},
		{
			testName: "php serialize simple string shrinks after replacement",
			in:       []byte(`s:5:\"hello\";`),
			out:      []byte(`s:2:\"hi\";`),
			replacements: []*Replacement{
				{
					From: []byte("hello"),
					To:   []byte("hi"),
				},
			},
		},
		{
			testName: "php serialize byte length counts utf8 bytes",
			in:       []byte(`s:5:\"café\";`),
			out:      []byte(`s:4:\"cafe\";`),
			replacements: []*Replacement{
				{
					From: []byte("café"),
					To:   []byte("cafe"),
				},
			},
		},
		{
			testName: "php serialize dump escaped null byte counts as one byte",
			in:       []byte(`s:3:\"a\0b\";`),
			out:      []byte(`s:5:\"a\0bee\";`),
			replacements: []*Replacement{
				{
					From: []byte("b"),
					To:   []byte("bee"),
				},
			},
		},
		{
			testName: "php serialize dump escaped newline counts as one byte",
			in:       []byte(`s:10:\"line\nbreak\";`),
			out:      []byte(`s:9:\"row\nbreak\";`),
			replacements: []*Replacement{
				{
					From: []byte("line"),
					To:   []byte("row"),
				},
			},
		},
		{
			testName: "php serialize array with adjacent string tokens",
			in:       []byte(`a:2:{i:0;s:3:\"one\";i:1;s:3:\"two\";}`),
			out:      []byte(`a:2:{i:0;s:4:\"oone\";i:1;s:4:\"twoo\";}`),
			replacements: []*Replacement{
				{
					From: []byte("o"),
					To:   []byte("oo"),
				},
			},
		},
		{
			testName: "php serialize array repairs string while leaving scalar tokens alone",
			in:       []byte(`a:2:{i:0;b:1;i:1;s:3:\"yes\";}`),
			out:      []byte(`a:2:{i:0;b:1;i:1;s:4:\"yeah\";}`),
			replacements: []*Replacement{
				{
					From: []byte("yes"),
					To:   []byte("yeah"),
				},
			},
		},
		{
			testName: "php serialize nested array repairs inner string token",
			in:       []byte(`a:2:{s:4:\"meta\";a:2:{i:0;s:3:\"old\";i:1;i:7;}s:4:\"flag\";b:1;}`),
			out:      []byte(`a:2:{s:4:\"meta\";a:2:{i:0;s:5:\"newer\";i:1;i:7;}s:4:\"flag\";b:1;}`),
			replacements: []*Replacement{
				{
					From: []byte("old"),
					To:   []byte("newer"),
				},
			},
		},
		{
			testName:     "serialized array inside string repairs both lengths",
			in:           []byte(`a:1:{s:4:\"test\";s:44:\"a:1:{s:3:\"url\";s:20:\"https://example.org/\";}\";}`),
			out:          []byte(`a:1:{s:4:\"test\";s:41:\"a:1:{s:3:\"url\";s:17:\"https://test.com/\";}\";}`),
			replacements: []*Replacement{{From: []byte("example.org"), To: []byte("test.com")}},
		},
		{
			testName:     "outer length includes the extra digit in the inner length",
			in:           []byte(`s:26:\"a:1:{i:0;s:9:\"example.x\";}\";`),
			out:          []byte(`s:28:\"a:1:{i:0;s:10:\"example.xy\";}\";`),
			replacements: []*Replacement{{From: []byte(".x"), To: []byte(".xy")}},
		},
		{
			testName: "php serialize-looking literal content stays inside outer string",
			in:       []byte(`s:24:\"prefix s:3:\"old\"; suffix\";`),
			out:      []byte(`s:26:\"prefix s:3:\"newer\"; suffix\";`),
			replacements: []*Replacement{
				{
					From: []byte("old"),
					To:   []byte("newer"),
				},
			},
		},
		{
			testName: "php serialize malformed oversized byte count remains unchanged",
			in:       []byte(`s:6:\"short\";`),
			out:      []byte(`s:6:\"short\";`),
			replacements: []*Replacement{
				{
					From: []byte("short"),
					To:   []byte("longer"),
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			line := append([]byte{}, test.in...)

			replaced := FixLine(&line, test.replacements)

			if !bytes.Equal(*replaced, test.out) {
				t.Error("Expected:", string(test.out), "Actual:", string(*replaced))
			}
		})
	}
}

func TestMultiReplace(t *testing.T) {
	var tests = []struct {
		testName     string
		in           []byte
		out          []byte
		replacements []*Replacement
	}{
		{
			testName: "simple test",
			in:       []byte("http://automattic.com"),
			out:      []byte("https://automattic.org"),
			replacements: []*Replacement{
				{
					From: []byte("http:"),
					To:   []byte("https:"),
				},
				{
					From: []byte("automattic.com"),
					To:   []byte("automattic.org"),
				},
			},
		},
		{
			testName: "overlapping",
			in:       []byte("http://automattic.com"),
			out:      []byte("https://automattic.org"),
			replacements: []*Replacement{
				{
					From: []byte("http:"),
					To:   []byte("https:"),
				},
				{
					From: []byte("//automattic.com"),
					To:   []byte("//automattic.org"),
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			replaced := FixLine(&test.in, test.replacements)

			if !bytes.Equal(*replaced, test.out) {
				t.Error("Expected:", string(test.out), "Actual:", string(*replaced))
			}
		})
	}
}

func TestFix(t *testing.T) {
	var tests = []struct {
		testName string
		from     []byte
		to       []byte
	}{
		{
			testName: "Empty string",
			from:     []byte(`s:10:\"\";`),
			to:       []byte(`s:0:\"\";`),
		},
		{
			testName: "Empty string (corrected)",
			from:     []byte(`s:0:\"\";`),
			to:       []byte(`s:0:\"\";`),
		},
		{
			testName: "Empty string (escaped quotes)",
			from:     []byte(`s:0:\"\";`),
			to:       []byte(`s:0:\"\";`),
		},
		{
			testName: "Line break",
			from:     []byte(`s:0:\"line\\nbreak\";`),
			to:       []byte(`s:11:\"line\\nbreak\";`),
		},
		{
			testName: "Escaped URL",
			from:     []byte(`s:0:\"https:\\/\\/automattic.com\";`),
			to:       []byte(`s:24:\"https:\\/\\/automattic.com\";`),
		},
		{
			testName: "Many escaped characters (including escaped backslash)",
			from:     []byte(`s:0:\"\t\r\n \t\r\n \t\r\n \\ <a href=\"https://example.com\">Many\tescaped\tcharacters</a>\";`),
			to:       []byte(`s:71:\"\t\r\n \t\r\n \t\r\n \\ <a href=\"https://example.com\">Many\tescaped\tcharacters</a>\";`),
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			fixed := fix(&test.from)
			if !bytes.Equal(fixed, test.to) {
				t.Error("Expected:", string(test.to), "Actual:", string(fixed))
			}
		})
	}
}

func TestFixLineMalformedSerializedData(t *testing.T) {
	var tests = []struct {
		testName string
		in       []byte
	}{
		{
			testName: "claimed byte count larger than content",
			in:       []byte(`s:100:\"short\";`),
		},
		{
			testName: "prefix only incomplete marker",
			in:       []byte(`s:10:\"`),
		},
		{
			testName: "unterminated serialized content before EOF",
			in:       []byte(`s:5:\"short`),
		},
		{
			testName: "incomplete trailing escape near EOF",
			in:       []byte(`s:10:\"short\`),
		},
		{
			testName: "EOF during terminator probe after declared byte count reached",
			in:       []byte(`s:1:\"a\`),
		},
		{
			testName: "EOF during escaped byte pair before declared byte count reached",
			in:       []byte(`s:2:\"a\`),
		},
		{
			testName: "overflowing declared byte count",
			in:       []byte(`s:999999999999999999999999:\"x\";`),
		},
		{
			testName: "negative-ish overflowing declared byte count via even-larger digits",
			in:       []byte(`s:99999999999999999999999999999999999999999999999999:\"x\";`),
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			line := append([]byte{}, test.in...)
			expected := append([]byte{}, test.in...)

			replaced := FixLine(&line, []*Replacement{
				{
					From: []byte("short"),
					To:   []byte("longer"),
				},
			})

			if !bytes.Equal(*replaced, expected) {
				t.Error("Expected:", string(expected), "Actual:", string(*replaced))
			}
		})
	}
}

func TestGetUnescapedBytesIfEscapedMalformedInput(t *testing.T) {
	var tests = []struct {
		testName string
		in       []byte
		out      []byte
	}{
		{
			testName: "nil input",
			in:       nil,
			out:      nil,
		},
		{
			testName: "single backslash",
			in:       []byte(`\`),
			out:      []byte(`\`),
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			unescaped := getUnescapedBytesIfEscaped(test.in)

			if !bytes.Equal(unescaped, test.out) {
				t.Error("Expected:", string(test.out), "Actual:", string(unescaped))
			}
		})
	}
}

func TestUnescapeContentMalformedTrailingBackslash(t *testing.T) {
	var tests = []struct {
		testName string
		in       []byte
		out      []byte
	}{
		{
			testName: "trailing single backslash",
			in:       []byte(`short\`),
			out:      []byte(`short\`),
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			unescaped := unescapeContent(test.in)

			if !bytes.Equal(unescaped, test.out) {
				t.Error("Expected:", string(test.out), "Actual:", string(unescaped))
			}
		})
	}
}

func TestSQLBinaryEscapes(t *testing.T) {
	for _, test := range []struct {
		input []byte
		want  []byte
	}{
		{[]byte(`\0`), []byte{0}},
		{[]byte(`\Z`), []byte{0x1a}},
		{[]byte(`\q`), []byte{'q'}},
		{[]byte(`\f`), []byte{'f'}},
		{[]byte(`\%`), []byte(`\%`)},
		{[]byte(`\_`), []byte(`\_`)},
	} {
		if got := getUnescapedBytesIfEscaped(test.input); !bytes.Equal(got, test.want) {
			t.Errorf("unescape %q: got %v, want %v", test.input, got, test.want)
		}
	}
}

func TestFixLineMySQLUnknownAndWildcardEscapes(t *testing.T) {
	for _, test := range []struct {
		name, input, want string
	}{
		{"unknown escape", `s:5:\"a\qold\";`, `s:7:\"a\qnewer\";`},
		{"percent escape", `s:6:\"a\%old\";`, `s:8:\"a\%newer\";`},
		{"underscore escape", `s:6:\"a\_old\";`, `s:8:\"a\_newer\";`},
	} {
		t.Run(test.name, func(t *testing.T) {
			line := []byte(test.input)
			got := FixLine(&line, []*Replacement{{From: []byte("old"), To: []byte("newer")}})
			if string(*got) != test.want {
				t.Fatalf("got %q, want %q", *got, test.want)
			}
		})
	}
}

func TestFixLinePreservesOverlongSerializedString(t *testing.T) {
	for _, input := range []string{`s:3:\"abcd\";`, `s:1:\"\%\";`} {
		line := []byte(input)
		got := FixLine(&line, []*Replacement{{From: []byte("abcd"), To: []byte("xyzz")}})
		if string(*got) != input {
			t.Errorf("got %q, want unchanged %q", *got, input)
		}
	}
}

func TestFixLineSQLControlZ(t *testing.T) {
	line := []byte(`s:5:\"a\Zold\";`)
	want := []byte(`s:7:\"a\Znewer\";`)
	got := FixLine(&line, []*Replacement{{From: []byte("old"), To: []byte("newer")}})
	if !bytes.Equal(*got, want) {
		t.Fatalf("got %q, want %q", *got, want)
	}
}

func TestFixLineRawSerializationLikeText(t *testing.T) {
	line := []byte(`INSERT INTO t VALUES ('text s:4:"xxxx"; literal', 'news s:999:" unmatched xxxx');`)
	want := []byte(`INSERT INTO t VALUES ('text s:4:"yyyyy"; literal', 'news s:999:" unmatched yyyyy');`)
	got := FixLine(&line, []*Replacement{{From: []byte("xxxx"), To: []byte("yyyyy")}})
	if !bytes.Equal(*got, want) {
		t.Fatalf("got %q, want %q", *got, want)
	}
}

func TestFixLineSQLSerializedBinaryBytes(t *testing.T) {
	line := append([]byte(`s:5:\"`), []byte{0, 0xff, 'o', 'l', 'd'}...)
	line = append(line, []byte(`\";`)...)
	want := append([]byte(`s:7:\"`), []byte{0, 0xff, 'n', 'e', 'w', 'e', 'r'}...)
	want = append(want, []byte(`\";`)...)
	got := FixLine(&line, []*Replacement{{From: []byte("old"), To: []byte("newer")}})
	if !bytes.Equal(*got, want) {
		t.Fatalf("got %q, want %q", *got, want)
	}
}
