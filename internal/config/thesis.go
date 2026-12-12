// Package config defines thesis.toml (schema_version 1): the single
// student-owned, human-editable metadata source. Typst reads the same
// file via toml(); this package validates it in Go.
package config

// Thesis is the root of thesis.toml.
type Thesis struct {
	SchemaVersion int        `toml:"schema_version"`
	Thesis        ThesisInfo `toml:"thesis"`
	Student       Student    `toml:"student"`
	Advisor       Advisor    `toml:"advisor"`
	University    University `toml:"university"`
	Format        Format     `toml:"format"`
	Locales       Locales    `toml:"locales"`
}

// ThesisInfo holds document-level metadata.
type ThesisInfo struct {
	Title        string `toml:"title"`
	Language     string `toml:"language"` // "en" | "vi"
	AcademicYear string `toml:"academic_year"`
}

// Student holds student identity fields.
type Student struct {
	Name      string `toml:"name"`
	StudentID string `toml:"student_id"`
	Class     string `toml:"class"`
}

// Advisor holds advisor identity fields.
type Advisor struct {
	Name string `toml:"name"`
}

// University holds institution fields.
type University struct {
	Name    string `toml:"name"`
	Faculty string `toml:"faculty"`
}

// Format holds maintainer-preset selections plus small Typst preferences.
// Zero values mean "use the template default" (13pt / 0.25cm leading).
type Format struct {
	Ruleset       string  `toml:"ruleset"`        // "ctu-primary" | "ctu-legacy"
	CitationStyle string  `toml:"citation_style"` // "ieee" | "apa"
	RunningTitle  bool    `toml:"running_title"`
	FontSizePt    float64 `toml:"font_size_pt,omitempty"` // body font size, default 13
	LeadingCm     float64 `toml:"leading_cm,omitempty"`   // extra line spacing in cm, default 0.25
}

// Locales holds per-language localized fields.
type Locales struct {
	En Locale `toml:"en"`
	Vi Locale `toml:"vi"`
}

// Locale is one language's localized thesis fields.
type Locale struct {
	Major         string     `toml:"major"`
	Program       string     `toml:"program"`
	Degree        string     `toml:"degree"`
	Date          string     `toml:"date"`
	Location      string     `toml:"location"`
	ShortTitle    string     `toml:"short_title"`
	Keywords      []string   `toml:"keywords"`
	Abbreviations [][]string `toml:"abbreviations"`
}

// LocaleFor returns the locale table for a language code ("vi" → Vi, else En).
func (t *Thesis) LocaleFor(lang string) *Locale {
	if lang == "vi" {
		return &t.Locales.Vi
	}
	return &t.Locales.En
}

// Defaults returns a valid placeholder configuration for lang ("en"|"vi").
func Defaults(lang string) *Thesis {
	if lang != "vi" && lang != "en" {
		lang = "en"
	}
	return &Thesis{
		SchemaVersion: 1,
		Thesis: ThesisInfo{
			Title:        "Your Thesis Title Here",
			Language:     lang,
			AcademicYear: "2026-2027",
		},
		Student: Student{Name: "Your Name", StudentID: "B1234567", Class: "Your Class"},
		Advisor: Advisor{Name: "Dr. Advisor Name"},
		University: University{
			Name:    "Can Tho University",
			Faculty: "College of Information and Communication Technology",
		},
		Format: Format{Ruleset: "ctu-primary", CitationStyle: "ieee", RunningTitle: false, FontSizePt: 13, LeadingCm: 0.25},
		Locales: Locales{
			En: Locale{
				Major: "INFORMATION TECHNOLOGY", Program: "High-Quality Program",
				Degree: "BACHELOR OF ENGINEERING", Date: "December 2026", Location: "Can Tho",
				ShortTitle:    "SHORT TITLE FOR HEADERS",
				Keywords:      []string{"keyword 1", "keyword 2", "keyword 3", "keyword 4", "keyword 5"},
				Abbreviations: [][]string{{"API", "Application Programming Interface"}, {"CTU", "Can Tho University"}},
			},
			Vi: Locale{
				Major: "Công nghệ Thông tin", Program: "Chất lượng cao",
				Degree: "KỸ SƯ", Date: "Tháng 12/2026", Location: "Cần Thơ",
				ShortTitle:    "TIÊU ĐỀ NGẮN",
				Keywords:      []string{"từ khóa 1", "từ khóa 2", "từ khóa 3", "từ khóa 4", "từ khóa 5"},
				Abbreviations: [][]string{{"API", "Giao diện lập trình ứng dụng"}, {"CTU", "Đại học Cần Thơ"}},
			},
		},
	}
}
