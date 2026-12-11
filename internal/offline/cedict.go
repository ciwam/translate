package offline

import (
	"bufio"
	"compress/gzip"
	_ "embed"
	"strings"
	"sync"
)

// cedict.gz is the CC-CEDICT community dictionary (MDBG export, CC-BY-SA
// 4.0), gzipped (~4MB compressed, ~120k entries). Embedded so offline
// translation needs no data file alongside the binary.
//
//go:embed data/cedict.txt.gz
var cedictGZ []byte

// cedictEn and cedictZh hold the parsed dictionary, built lazily on first
// use (parsing 120k lines takes ~100ms; only offline lookups pay it).
var (
	cedictOnce sync.Once
	cedictEn   map[string][]string // english (lowercase) -> []pinyin-less zh variants
	cedictZh   map[string]string   // simplified chinese -> first english
)

// parseCedict builds the lookup maps from the embedded dictionary.
// Entry format: 简体 繁體 [pinyin] /english 1/english 2/...
func parseCedict() {
	cedictEn = map[string][]string{}
	cedictZh = map[string]string{}
	gz, err := gzip.NewReader(strings.NewReader(string(cedictGZ)))
	if err != nil {
		return
	}
	defer gz.Close()
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || line[0] == '#' {
			continue
		}
		sp := strings.IndexByte(line, ' ')
		if sp < 0 {
			continue
		}
		// Field 1 is Traditional, field 2 is Simplified — use the
		// Simplified form for the zh lookup key.
		rest := line[sp+1:]
		sp2 := strings.IndexByte(rest, ' ')
		if sp2 < 0 {
			continue
		}
		simp := rest[:sp2]
		// English definitions live between the ']' closing the pinyin and
		// the last '/': 简体 繁體 [pinyin] /def 1/def 2/.
		br := strings.IndexByte(rest, ']')
		slash := strings.LastIndexByte(rest, '/')
		if br < 0 || slash < 0 || slash <= br {
			continue
		}
		defs := rest[br+1 : slash]
		for _, def := range strings.Split(defs, "/") {
			def = strings.TrimSpace(def)
			if def == "" {
				continue
			}
			// A definition may itself be "; "-joined — take the first
			// sense only so zh→en output stays a word, not a sentence.
			if i := strings.Index(def, ";"); i > 0 {
				def = strings.TrimSpace(def[:i])
			}
			// Skip "see ..." cross-references: they point at another
			// entry and can carry pinyin/traditional junk.
			if strings.HasPrefix(strings.ToLower(def), "see ") {
				continue
			}
			// Strip parenthetical remarks ("(may refer to...)",
			// "(computing)"): notes, not the word.
			for {
				o := strings.IndexByte(def, '(')
				cl := strings.IndexByte(def, ')')
				if o < 0 || cl < o {
					break
				}
				def = strings.TrimSpace(def[:o] + def[cl+1:])
			}
			if def == "" {
				continue
			}
			low := strings.ToLower(def)
			cedictEn[low] = append(cedictEn[low], simp)
			if _, exists := cedictZh[simp]; !exists {
				cedictZh[simp] = def
			}
		}
	}
}

func ensureCedict() {
	cedictOnce.Do(parseCedict)
}

// CedictLookupEn translates an English word/phrase to Simplified Chinese
// via CC-CEDICT. Returns the first matching variant ("" when absent).
// Sense disambiguation without context is out of scope for the offline
// fallback — an imperfect but structure-preserving answer is the goal.
func CedictLookupEn(text string) string {
	ensureCedict()
	variants := cedictEn[strings.ToLower(strings.TrimSpace(text))]
	if len(variants) == 0 {
		return ""
	}
	return variants[0]
}

// CedictLookupZh translates Simplified Chinese to English (first def).
func CedictLookupZh(text string) string {
	ensureCedict()
	return cedictZh[strings.TrimSpace(text)]
}
