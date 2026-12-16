// Package text innehåller heuristisk textbehandling: segmentering,
// nyckelord, definitioner och citat.
//
// Funktionerna är avsiktligt beroendefria så att de kan användas utan
// externa NLP-bibliotek.
package text

import (
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// wordRe matchar ord med bokstäver och siffror.
var wordRe = regexp.MustCompile(`[\p{L}\p{N}][\p{L}\p{N}'’-]*`)

// definitionPatterns hittar definitioner av formen "X är ...".
//
// Mönstren kräver en tydlig definitionsmarkör. Det breda "X is ..." skulle
// annars göra varje beskrivande mening ("Sandra is more like my mother")
// till en definition av ett personnamn.
var definitionPatterns = []*regexp.Regexp{
	regexp.MustCompile(`^([\p{L}\p{N}'’-]+(?: [\p{L}\p{N}'’-]+){0,4}?) (?i:(?:is|are) )((?:a|an|the) .+)$`),
	regexp.MustCompile(`^([\p{L}\p{N}'’-]+(?: [\p{L}\p{N}'’-]+){0,4}?) (?i:refers to) (.+)$`),
	regexp.MustCompile(`^([\p{L}\p{N}'’-]+(?: [\p{L}\p{N}'’-]+){0,4}?) (?i:means) (.+)$`),
	regexp.MustCompile(`^([\p{L}\p{N}'’-]+(?: [\p{L}\p{N}'’-]+){0,4}?) (?i:is defined as) (.+)$`),
	regexp.MustCompile(`^([\p{L}\p{N}'’-]+(?: [\p{L}\p{N}'’-]+){0,4}?) (?i:stands for) (.+)$`),
	regexp.MustCompile(`^([\p{L}\p{N}'’-]+(?: [\p{L}\p{N}'’-]+){0,4}?) (?i:is called) (.+)$`),
	regexp.MustCompile(`^([\p{L}\p{N}'’-]+(?: [\p{L}\p{N}'’-]+){0,2}?)[:\-—] +(.+)$`),
	regexp.MustCompile(`^([\p{L}\p{N}'’-]+(?: [\p{L}\p{N}'’-]+){0,4}?) (?i:är )((?:en|ett) .+)$`),
	regexp.MustCompile(`^([\p{L}\p{N}'’-]+(?: [\p{L}\p{N}'’-]+){0,4}?) (?i:beskrivs som) (.+)$`),
	regexp.MustCompile(`^([\p{L}\p{N}'’-]+(?: [\p{L}\p{N}'’-]+){0,4}?) (?i:kan definieras som) (.+)$`),
}

// weakDefinition är meningar som ser ut som definitioner men beskriver en
// person eller en tillfällig egenskap snarare än ett begrepp.
func weakDefinition(definition string) bool {
	if len([]rune(definition)) < 8 {
		return true
	}
	// Siffror och ISBN-rader är inte definitioner.
	firstRune := []rune(definition)[0]
	if firstRune >= '0' && firstRune <= '9' {
		return true
	}
	words := strings.Fields(strings.ToLower(definition))
	if len(words) == 0 {
		return true
	}
	first := strings.Trim(words[0], ".,;:!?()[]\"'“”–—")
	weakStart := map[string]bool{
		"more": true, "less": true, "very": true, "really": true, "quite": true,
		"too": true, "so": true, "as": true, "like": true, "not": true, "no": true,
		"also": true, "just": true, "only": true, "even": true, "still": true,
		"often": true, "always": true, "never": true, "sometimes": true,
		"primarily": true, "mostly": true, "another": true, "such": true,
		"well": true, "yes": true, "okay": true, "oh": true,
		"hi": true, "hey": true, "thanks": true, "sorry": true,
		"while": true, "when": true, "where": true, "which": true,
		"who": true, "whose": true, "that": true, "this": true,
		"these": true, "those": true, "it": true, "its": true,
		"they": true, "their": true, "we": true, "our": true,
		"you": true, "your": true, "i": true, "my": true, "me": true,
		"us": true, "there": true, "here": true, "everyone": true,
		"everybody": true, "he": true, "she": true, "him": true, "her": true,
		"walking": true, "talking": true, "looking": true, "sitting": true,
		"standing": true, "going": true, "coming": true, "saying": true,
		"doing": true, "being": true, "having": true,
	}
	if weakStart[first] {
		return true
	}
	return false
}

// PersonWords markerar personbeskrivningar. De används bara för att
// avgöra om ett versaliserat ord är ett personnamn, inte för att rensa
// definitioner av vanliga begrepp.
var PersonWords = map[string]bool{
	"he": true, "she": true, "his": true, "her": true, "him": true,
	"himself": true, "herself": true, "mother": true, "father": true,
	"mom": true, "dad": true, "wife": true, "husband": true, "son": true,
	"daughter": true, "family": true, "man": true, "woman": true,
	"boy": true, "girl": true, "friend": true, "boss": true,
	"employee": true, "colleague": true, "neighbor": true, "neighbour": true,
	"lady": true, "gentleman": true, "guy": true, "kid": true,
	"author": true, "supervisor": true, "engineer": true, "manager": true,
	"startup": true, "business": true, "firm": true, "organization": true,
	"agency": true, "team": true, "department": true,
	"director": true, "president": true, "professor": true, "doctor": true,
	"teacher": true, "student": true, "writer": true, "editor": true,
	"consultant": true, "partner": true, "customer": true, "client": true,
	"town": true, "city": true, "village": true, "country": true,
	"company": true, "corporation": true, "factory": true, "plant": true,
	"office": true, "building": true, "street": true, "road": true,
	"river": true, "mountain": true, "island": true,
}

// isCapitalized svarar på om texten inleds med versal.
func isCapitalized(value string) bool {
	for _, r := range value {
		if r >= 'a' && r <= 'z' {
			return false
		}
		if r >= 'A' && r <= 'Z' {
			return true
		}
	}
	return false
}

// isAllCapitalized svarar på om texten enbart består av versaler.
func isAllCapitalized(value string) bool {
	letters := 0
	for _, r := range value {
		if r >= 'a' && r <= 'z' {
			return false
		}
		if r >= 'A' && r <= 'Z' {
			letters++
		}
	}
	return letters > 1
}

// LooksLikeProse svarar på om en text ser ut som förklaring och inte
// som kod eller en utdata.
func LooksLikeProse(value string) bool {
	codeMarks := []string{"@", "{", "}", "::", "=>", "();", "$", "<%", "/>", "()", "[]"}
	for _, mark := range codeMarks {
		if strings.Contains(value, mark) {
			return false
		}
	}
	words := strings.Fields(value)
	if len(words) < 3 {
		return false
	}
	odd := 0
	for _, word := range words {
		letters := 0
		for _, r := range word {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				letters++
			}
		}
		if letters*2 < len([]rune(word)) {
			odd++
		}
	}
	return odd*3 <= len(words)
}

// GenericWords är vanliga ord som sällan bär någon kunskap ensamma och
// därför inte är värda att vara koncept.
var GenericWords = map[string]bool{
	"unfortunately": true,
	"fortunately":   true,
	"sadly":         true,
	"happily":       true,
	"interestingly": true,
	"importantly":   true,
	"notably":       true,
	"generally":     true,
	"typically":     true,
	"frequently":    true,
	"particularly":  true,
	"especially":    true,
	"indeed":        true,
	"certainly":     true,
	"obviously":     true,
	"naturally":     true,
	"presumably":    true,
	"arguably":      true,
	"effectively":   true,
	"essentially":   true,
	"basically":     true,
	"ultimately":    true,
	"primarily":     true,
	"mainly":        true,
	"mostly":        true,
	"largely":       true,
	"partly":        true,
	"somewhat":      true,
	"slightly":      true,
	"barely":        true,
	"hardly":        true,
	"nearly":        true,
	"almost":        true,
	"roughly":       true,
	"approximately": true,
	"meanwhile":     true,
	"afterwards":    true,
	"elsewhere":     true,
	"everywhere":    true,
	"nowhere":       true,
	"somewhere":     true,
	"anywhere":      true,
	"therefore":     true,
	"hence":         true,
	"otherwise":     true,
	"instead":       true,
	"besides":       true,
	"likewise":      true,
	"similarly":     true,
	"consequently":  true,
	"accordingly":   true,
	"henceforth":    true,
	"thereafter":    true,
	"alternatively": true,
	"however":       true,
	"moreover":      true,
	"furthermore":   true,
	"nevertheless":  true,
	"nonetheless":   true,
	"anyway":        true,
	"actually":      true,
	"simply":        true,
	"just":          true,
	"really":        true,
	"quite":         true,
	"perhaps":       true,
	"maybe":         true,
	"probably":      true,
	"definitely":    true,
	"thus":          true,
	"beforehand":    true,
	"finally":       true,
	"initially":     true,
	"originally":    true,
	"previously":    true,
	"recently":      true,
	"currently":     true,
	"today":         true,
	"yesterday":     true,
	"tomorrow":      true,
	"later":         true,
	"sooner":        true,
	"again":         true,
	"twice":         true,
	"ever":          true,
	"sometimes":     true,
	"often":         true,
	"usually":       true,
	"rarely":        true,
	"seldom":        true,
	"everything":    true,
	"everyone":      true,
	"someone":       true,
	"anyone":        true,
	"nobody":        true,
	"somebody":      true,
	"here":          true,
	"there":         true,
	"then":          true,
	"than":          true,
	"given":         true,
	"when":          true,
	"once":          true,
	"string":        true,
	"system":        true,
	"build":         true,
	"test":          true,
	"tests":         true,
	"step":          true,
	"steps":         true,
	"class":         true,
	"module":        true,
	"method":        true,
	"function":      true,
	"value":         true,
	"values":        true,
	"name":          true,
	"names":         true,
	"type":          true,
	"types":         true,
	"list":          true,
	"lists":         true,
	"table":         true,
	"tables":        true,
	"row":           true,
	"rows":          true,
	"column":        true,
	"columns":       true,
	"file":          true,
	"files":         true,
	"folder":        true,
	"path":          true,
	"key":           true,
	"keys":          true,
	"text":          true,
	"code":          true,
	"data":          true,
	"result":        true,
	"results":       true,
	"output":        true,
	"input":         true,
	"error":         true,
	"errors":        true,
	"message":       true,
	"log":           true,
	"logs":          true,
	"user":          true,
	"users":         true,
	"time":          true,
	"date":          true,
	"number":        true,
	"count":         true,
	"size":          true,
	"order":         true,
	"group":         true,
	"case":          true,
	"cases":         true,
	"object":        true,
	"objects":       true,
	"item":          true,
	"items":         true,
	"page":          true,
	"pages":         true,
	"site":          true,
	"server":        true,
	"client":        true,
	"api":           true,
	"sql":           true,
	"tag":           true,
	"tags":          true,
	"script":        true,
	"scripts":       true,
	"command":       true,
	"option":        true,
	"options":       true,
	"version":       true,
	"release":       true,
	"feature":       true,
	"features":      true,
	"product":       true,
	"project":       true,
	"example":       true,
	"examples":      true,
	"question":      true,
	"answer":        true,
	"point":         true,
	"points":        true,
	"part":          true,
	"case study":    true,
	"something":     true,
	"anything":      true,
	"nothing":       true,
	"other":         true,
	"others":        true,
	"many":          true,
	"much":          true,
	"more":          true,
	"most":          true,
	"some":          true,
	"all":           true,
	"own":           true,
	"same":          true,
	"first":         true,
	"second":        true,
	"third":         true,
	"next":          true,
	"last":          true,
	"new":           true,
	"old":           true,
	"good":          true,
	"bad":           true,
	"best":          true,
	"great":         true,
	"small":         true,
	"large":         true,
	"long":          true,
	"short":         true,
	"little":        true,
	"big":           true,
	"different":     true,
	"important":     true,
	"possible":      true,
	"necessary":     true,
	"similar":       true,
	"common":        true,
	"simple":        true,
	"complex":       true,
	"easy":          true,
	"hard":          true,
	"difficult":     true,
	"getting":       true,
	"using":         true,
	"adding":        true,
	"creating":      true,
	"making":        true,
	"writing":       true,
	"reading":       true,
	"running":       true,
	"looking":       true,
	"trying":        true,
	"knowing":       true,
	"thinking":      true,
	"working":       true,
	"playing":       true,
	"starting":      true,
	"stopping":      true,
	"following":     true,
	"based":         true,
	"called":        true,
	"named":         true,
	"know":          true,
	"knows":         true,
	"see":           true,
	"sees":          true,
	"make":          true,
	"makes":         true,
	"take":          true,
	"takes":         true,
	"come":          true,
	"comes":         true,
	"go":            true,
	"goes":          true,
	"going":         true,
	"want":          true,
	"wants":         true,
	"use":           true,
	"uses":          true,
	"used":          true,
	"need":          true,
	"needs":         true,
	"try":           true,
	"tries":         true,
	"find":          true,
	"finds":         true,
	"ask":           true,
	"asks":          true,
	"work":          true,
	"works":         true,
	"call":          true,
	"calls":         true,
	"start":         true,
	"starts":        true,
	"show":          true,
	"shows":         true,
	"hear":          true,
	"hears":         true,
	"play":          true,
	"plays":         true,
	"run":           true,
	"runs":          true,
	"move":          true,
	"moves":         true,
	"live":          true,
	"believe":       true,
	"believe in":    true,
	"hold":          true,
	"holds":         true,
	"bring":         true,
	"happens":       true,
	"people":        true,
	"person":        true,
	"persons":       true,
	"man":           true,
	"men":           true,
	"woman":         true,
	"women":         true,
	"child":         true,
	"children":      true,
	"boy":           true,
	"girl":          true,
	"family":        true,
	"friend":        true,
	"friends":       true,
	"thing":         true,
	"things":        true,
	"way":           true,
	"ways":          true,
	"day":           true,
	"days":          true,
	"year":          true,
	"years":         true,
	"week":          true,
	"month":         true,
	"life":          true,
	"world":         true,
	"place":         true,
	"home":          true,
	"house":         true,
	"school":        true,
	"story":         true,
	"stories":       true,
	"book":          true,
	"books":         true,
	"word":          true,
	"words":         true,
	"another":       true,
	"whatever":      true,
	"whenever":      true,
	"wherever":      true,
	"whoever":       true,
	"where":         true,
	"self":          true,
	"outside":       true,
	"inside":        true,
	"above":         true,
	"below":         true,
	"behind":        true,
	"beyond":        true,
	"within":        true,
	"across":        true,
	"along":         true,
	"among":         true,
	"between":       true,
	"against":       true,
	"during":        true,
	"through":       true,
	"throughout":    true,
	"toward":        true,
	"towards":       true,
	"upon":          true,
	"underneath":    true,
	"whose":         true,
	"yeah":          true,
	"yes":           true,
	"okay":          true,
	"ok":            true,
	"sure":          true,
	"right":         true,
	"well":          true,
	"fine":          true,
	"listen":        true,
	"remember":      true,
	"wait":          true,
	"thanks":        true,
	"thank":         true,
	"sorry":         true,
	"please":        true,
	"hello":         true,
	"hi":            true,
	"hey":           true,
	"oh":            true,
	"ah":            true,
	"huh":           true,
	"hmm":           true,
	"suppose":       true,
	"think":         true,
	"tells":         true,
	"told":          true,
	"look":          true,
	"looks":         true,
	"mean":          true,
	"guess":         true,
	"anyhow":        true,
	"somehow":       true,
	"mine":          true,
	"yours":         true,
	"hers":          true,
	"ours":          true,
	"theirs":        true,
	"those":         true,
	"these":         true,
	"every":         true,
	"each":          true,
	"according":     true,
	"interview":     true,
	"money":         true,
	"information":   true,
	"technology":    true,
	"goal":          true,
	"goals":         true,
	"one":           true,
	"two":           true,
	"three":         true,
	"four":          true,
	"five":          true,
	"six":           true,
	"seven":         true,
	"eight":         true,
	"nine":          true,
	"ten":           true,
	"write":         true,
	"writes":        true,
	"provide":       true,
	"provides":      true,
	"sit":           true,
	"stands":        true,
	"lose":          true,
	"pay":           true,
	"meet":          true,
	"include":       true,
	"includes":      true,
	"continue":      true,
	"set":           true,
	"sets":          true,
	"learn":         true,
	"learns":        true,
	"change":        true,
	"changes":       true,
	"lead":          true,
	"leads":         true,
	"understand":    true,
	"understands":   true,
	"watch":         true,
	"watches":       true,
	"follow":        true,
	"follows":       true,
	"stop":          true,
	"stops":         true,
	"create":        true,
	"creates":       true,
	"builds":        true,
	"solve":         true,
	"solves":        true,
	"check":         true,
	"checks":        true,
	"download":      true,
	"downloads":     true,
	"upload":        true,
	"uploads":       true,
	"print":         true,
	"prints":        true,
	"search":        true,
	"searches":      true,
	"click":         true,
	"clicks":        true,
	"press":         true,
	"presses":       true,
	"return":        true,
	"returns":       true,
	"define":        true,
	"defines":       true,
	"delete":        true,
	"deletes":       true,
	"update":        true,
	"updates":       true,
	"insert":        true,
	"inserts":       true,
	"select":        true,
	"selects":       true,
	"install":       true,
	"installs":      true,
	"configure":     true,
	"configures":    true,
	"implement":     true,
	"implements":    true,
	"generate":      true,
	"generates":     true,
	"execute":       true,
	"executes":      true,
	"enable":        true,
	"enables":       true,
	"disable":       true,
	"disables":      true,
	"connect":       true,
	"connects":      true,
	"receive":       true,
	"receives":      true,
	"accept":        true,
	"accepts":       true,
	"reject":        true,
	"rejects":       true,
	"allow":         true,
	"allows":        true,
	"support":       true,
	"supports":      true,
	"require":       true,
	"requires":      true,
	"contains":      true,
	"represents":    true,
	"means":         true,
	"helps":         true,
	"gives":         true,
}

// LooksLikeIndex svarar på om en text ser ut som ett register över
// sidnumreferenser. I ett register står siffror tätt, i vanlig brödtext
// förekommer de sparsamt.
func LooksLikeIndex(s string) bool {
	if len(s) < 10_000 {
		return false
	}
	words := Tokens(s)
	if len(words) == 0 {
		return false
	}
	withDigit := 0
	for _, word := range words {
		for _, r := range word {
			if r >= '0' && r <= '9' {
				withDigit++
				break
			}
		}
	}
	return float64(withDigit)/float64(len(words)) > 0.25
}

// Definition är en term tillsammans med sin definition.
type Definition struct {
	Term       string
	Definition string
}

// Stopwords är ord som inte bär någon betydelse i nyckelordssammanställningar.
var Stopwords = map[string]bool{}

// LeadingConnectives är ord som inleder en sats och ska hoppas över
// när termer extraheras.
var LeadingConnectives = map[string]bool{
	"unlike": true, "whereas": true, "because": true, "although": true,
	"though": true, "while": true, "when": true, "whenever": true,
	"since": true, "after": true, "before": true, "however": true,
	"but": true, "so": true, "thus": true, "therefore": true,
	"moreover": true, "furthermore": true, "and": true, "or": true, "if": true,
}

// quoteMarkers markerar stycken som innehåller tankeväckande formuleringar.
var quoteMarkers = []string{
	"key insight", "important", "crucial", "essential", "fundamental",
	"in fact", "the point is", "remember that", "the main idea", "central to",
	"critical", "viktig", "nyckel", "central", "avgörande", "kärnan", "kom ihåg",
}

// abbreviations är förkortningar som inte avslutar en mening.
var abbreviations = map[string]bool{
	"mr": true, "mrs": true, "ms": true, "dr": true, "prof": true,
	"etc": true, "e.g": true, "i.e": true, "vs": true, "cf": true, "ca": true,
}

func init() {
	for _, word := range []string{
		"the", "and", "for", "that", "have", "with", "this", "from", "they",
		"not", "are", "but", "was", "were", "will", "would", "there", "their",
		"what", "about", "which", "when", "make", "can", "like", "just", "know",
		"take", "into", "your", "some", "them", "then", "than", "these", "other",
		"been", "more", "also", "because", "does", "doing", "each", "very",
		"much", "such", "only", "own", "same", "too", "how", "why", "who",
		"whom", "here", "all", "any", "both", "he", "she", "it", "we", "you",
		"i", "is", "in", "on", "at", "to", "of", "as", "by", "or", "an", "be",
		"if", "so", "up", "out", "no", "yes", "one", "two", "may", "might",
		"must", "shall", "am", "being", "having",
		"och", "att", "det", "som", "en", "ett", "för", "med", "den", "de",
		"inte", "har", "hade", "är", "var", "men", "eller", "om", "på", "av",
		"till", "från", "kan", "ska", "skall", "vill", "blev", "blir", "vad",
		"vem", "hur", "när", "där", "här", "sig", "sin", "sina", "sitt",
		"mycket", "alla", "andra", "över", "under", "upp", "ner", "in", "ut",
		"efter", "före", "mellan", "utan",
	} {
		Stopwords[word] = true
	}
}

// Normalize normaliserar whitespace och unicode.
func Normalize(s string) string {
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.ReplaceAll(s, "\u00ad", "")
	fields := strings.Fields(s)
	return strings.Join(fields, " ")
}

// Tokens delar texten i lowercase-ord.
func Tokens(s string) []string {
	matches := wordRe.FindAllString(s, -1)
	tokens := make([]string, 0, len(matches))
	for _, match := range matches {
		tokens = append(tokens, strings.ToLower(match))
	}
	return tokens
}

// ContentWords tokeniserar och filtrerar bort stoppord och korta ord.
func ContentWords(s string) []string {
	var words []string
	for _, token := range Tokens(s) {
		if Stopwords[token] || len([]rune(token)) <= 2 {
			continue
		}
		words = append(words, token)
	}
	return words
}

// Sentences delar text i meningar med enkla heuristiker.
func Sentences(s string) []string {
	s = Normalize(s)
	if s == "" {
		return nil
	}
	runes := []rune(s)
	var parts []string
	start := 0
	for i := 0; i < len(runes); i++ {
		if runes[i] != '.' && runes[i] != '!' && runes[i] != '?' {
			continue
		}
		if i+1 < len(runes) && !unicode.IsSpace(runes[i+1]) {
			continue
		}
		part := strings.TrimSpace(string(runes[start : i+1]))
		if part != "" {
			parts = append(parts, part)
		}
		start = i + 1
	}
	if rest := strings.TrimSpace(string(runes[start:])); rest != "" {
		parts = append(parts, rest)
	}

	// Slå ihop meningar som avslutas med en förkortning.
	var merged []string
	for _, part := range parts {
		if len(merged) > 0 {
			last := merged[len(merged)-1]
			tail := strings.ToLower(strings.TrimRight(strings.TrimSpace(last), ".!?"))
			if idx := strings.LastIndex(tail, " "); idx >= 0 {
				tail = tail[idx+1:]
			}
			if abbreviations[tail] {
				merged[len(merged)-1] = last + " " + part
				continue
			}
		}
		merged = append(merged, part)
	}
	return merged
}

// Keywords returnerar frekvensbaserade nyckelord.
func Keywords(s string, limit int) []string {
	counts := TermFrequencies(s)
	type kv struct {
		word  string
		count int
	}
	pairs := make([]kv, 0, len(counts))
	for word, count := range counts {
		pairs = append(pairs, kv{word, count})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count != pairs[j].count {
			return pairs[i].count > pairs[j].count
		}
		return pairs[i].word < pairs[j].word
	})
	if len(pairs) > limit {
		pairs = pairs[:limit]
	}
	words := make([]string, 0, len(pairs))
	for _, pair := range pairs {
		words = append(words, pair.word)
	}
	return words
}

// TermFrequencies räknar förekomster av innehållsord.
func TermFrequencies(s string) map[string]int {
	counts := map[string]int{}
	for _, word := range ContentWords(s) {
		counts[word]++
	}
	return counts
}

// backMatterTitles är avsnitt som inte hör till bokens innehåll.
var backMatterTitles = map[string]bool{
	"index": true, "about the author": true, "about the authors": true,
	"colophon": true, "copyright": true, "cover": true, "title page": true,
	"dedication": true, "acknowledgments": true, "acknowledgements": true,
	"also by": true, "praise": true, "production editor": true,
	"bibliography": true, "references": true, "further reading": true,
	"appendix": true,
}

// IsBackMatter svarar på om en kapiteltitel är index, kolofon eller
// liknande och alltså inte hör till bokens innehåll.
func IsBackMatter(title string) bool {
	return backMatterTitles[strings.ToLower(strings.TrimSpace(title))]
}

// ChapterSummary väljer de första beskrivande meningarna i ett kapitel.
//
// Vanlig frekvenssammanfattning fastnar lätt i dialog och upprepningar.
// Här hoppas repliker och mycket korta meningar över, så att
// sammanfattningen beskriver kapitlets innehåll i stället för en enskild
// replikväxling.
func ChapterSummary(s string, maxSentences int) string {
	sents := Sentences(s)
	var chosen []string
	for _, sentence := range sents {
		if quoteRatio(sentence) > 0.2 || len(strings.Fields(sentence)) < 6 {
			continue
		}
		if boilerplate(sentence) {
			continue
		}
		chosen = append(chosen, sentence)
		if len(chosen) == maxSentences {
			break
		}
	}
	if len(chosen) == 0 {
		if len(sents) <= maxSentences {
			return strings.Join(sents, " ")
		}
		return strings.Join(sents[:maxSentences], " ")
	}
	return strings.Join(chosen, " ")
}

// boilerplate känner igen förlags- och copyrighttext som inte säger
// något om kapitlets innehåll.
func boilerplate(sentence string) bool {
	lower := strings.ToLower(sentence)
	for _, marker := range []string{
		"early release", "all rights reserved", "isbn", "o’reilly", "o'reilly",
		"copyright ©", "published by", "raw and unedited", "work in progress",
		"this is a work", "defmacro software", "this will be the",
		"of the final book", "how we might improve", "printed in the united states",
		"gravenstein highway", "sebastopol", "online editions", "oreilly.com",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

// quoteRatio ger hur stor del av tecknen som står inom citattecken.
func quoteRatio(s string) float64 {
	runes := []rune(s)
	if len(runes) == 0 {
		return 0
	}
	inside := 0
	quoted := 0
	for _, r := range runes {
		switch r {
		case '“', '”', '"':
			inside = 1 - inside
			continue
		}
		if inside == 1 {
			quoted++
		}
	}
	return float64(quoted) / float64(len(runes))
}

// Summarize bygger en sammanfattning baserad på nyckelordsfrekvens och position.
func Summarize(s string, maxSentences int) string {
	sents := Sentences(s)
	if len(sents) <= maxSentences {
		return strings.Join(sents, " ")
	}
	counts := TermFrequencies(s)
	if len(counts) == 0 {
		return strings.Join(sents[:maxSentences], " ")
	}
	maxFreq := 0
	for _, count := range counts {
		if count > maxFreq {
			maxFreq = count
		}
	}
	total := len(sents)
	type scored struct {
		score float64
		index int
	}
	var ranked []scored
	for index, sentence := range sents {
		words := ContentWords(sentence)
		if len(words) == 0 {
			continue
		}
		unique := map[string]bool{}
		sum := 0.0
		for _, word := range words {
			if unique[word] {
				continue
			}
			unique[word] = true
			sum += float64(counts[word]) / float64(maxFreq)
		}
		score := sum / math.Sqrt(float64(len(unique)))
		score *= 1.0 + 0.25*(1-float64(index)/float64(total))
		ranked = append(ranked, scored{score, index})
	}
	sort.Slice(ranked, func(i, j int) bool { return ranked[i].score > ranked[j].score })
	if len(ranked) > maxSentences {
		ranked = ranked[:maxSentences]
	}
	indexes := make([]int, 0, len(ranked))
	for _, item := range ranked {
		indexes = append(indexes, item.index)
	}
	sort.Ints(indexes)
	chosen := make([]string, 0, len(indexes))
	for _, index := range indexes {
		chosen = append(chosen, sents[index])
	}
	return strings.Join(chosen, " ")
}

// FindDefinitions hittar definitioner av formen "X är ...".
func FindDefinitions(s string, limit int) []Definition {
	var found []Definition
	seen := map[string]bool{}
	for _, sentence := range Sentences(s) {
		// Citattecken före en replik ska inte hindra definitionen
		// ("Throughput is the money coming in.").
		sentence = strings.Trim(sentence, "\"'“”‘’ ")
		for patternIndex, pattern := range definitionPatterns {
			match := pattern.FindStringSubmatch(sentence)
			if match == nil {
				continue
			}
			term := strings.Trim(strings.TrimSpace(match[1]), " .,")
			definition := strings.Trim(strings.TrimSpace(match[2]), " .,")
			if term == "" || definition == "" {
				continue
			}
			words := strings.Fields(term)
			if len(words) == 0 {
				continue
			}
			first := strings.ToLower(words[0])
			if Stopwords[first] || LeadingConnectives[first] {
				continue
			}
			if len([]rune(definition)) < 8 || len([]rune(definition)) > 400 {
				continue
			}
			if !LooksLikeProse(definition) {
				continue
			}
			if len(words) == 1 && GenericWords[first] {
				continue
			}
			// En etikett i versaler följd av kolon är en diagrampost
			// ("CHURCH: Activity to enjoy together"), inte en definition.
			if patternIndex == 6 && isAllCapitalized(term) && IsCommonEnglish(term) {
				continue
			}
			// Kolon i löptext är oftast repliker ("Mara: If ..."), inte
			// definitioner. Kräv att förklaringen börjar med ett
			// innehållsord.
			if patternIndex == 6 {
				// Kolon efter ett enskilt versaliserat ord är nästan
				// alltid en rubrik eller en replik ("Alex: ...").
				if len(words) == 1 && isCapitalized(term) {
					continue
				}
				firstWord := strings.Trim(strings.Fields(strings.ToLower(definition))[0], ".,;:!?()[]\"'“”–—")
				if Stopwords[firstWord] || GenericWords[firstWord] || strings.Contains(firstWord, "'") {
					continue
				}
			}
			if weakDefinition(definition) {
				continue
			}
			// En definition som upprepar termen gång på gång är sannolikt
			// flera rubriker som sammanslagnits, inte en förklaring.
			if strings.Count(strings.ToLower(definition), strings.ToLower(term)) > 2 {
				continue
			}
			key := strings.ToLower(term)
			if seen[key] {
				continue
			}
			seen[key] = true
			found = append(found, Definition{Term: term, Definition: definition})
			break
		}
		if len(found) >= limit {
			break
		}
	}
	return found
}

// FindQuotes hittar tankeväckande stycken med kända markörer.
func FindQuotes(s string, limit int) []string {
	var quotes []string
	for _, sentence := range Sentences(s) {
		lowered := strings.ToLower(sentence)
		matched := false
		for _, marker := range quoteMarkers {
			if strings.Contains(lowered, marker) {
				matched = true
				break
			}
		}
		if !matched && strings.Count(sentence, `"`) >= 2 && len([]rune(sentence)) < 400 {
			matched = true
		}
		if matched {
			quotes = append(quotes, sentence)
		}
		if len(quotes) >= limit {
			break
		}
	}
	return quotes
}

// Similarity mäter överlapp mellan två texters nyckelord.
func Similarity(left, right string) float64 {
	a := map[string]bool{}
	b := map[string]bool{}
	for _, word := range ContentWords(left) {
		a[word] = true
	}
	for _, word := range ContentWords(right) {
		b[word] = true
	}
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	overlap := 0
	for word := range a {
		if b[word] {
			overlap++
		}
	}
	return float64(overlap) / float64(len(a)+len(b)-overlap)
}
