package catalog

// Level is the FRBR entity a contribution attaches to.
type Level string

const (
	LevelWork          Level = "work"
	LevelExpression    Level = "expression"
	LevelManifestation Level = "manifestation"
)

var workRoleCodes = map[string]WorkRole{
	"aut": WorkRoleAuthor,
	"adp": WorkRoleAdapter,
	"ill": WorkRoleIllustrator,
	"art": WorkRoleArtist,
	"clr": WorkRoleColorist,
	"pht": WorkRolePhotographer,
	"ctg": WorkRoleCartographer,
	"ivr": WorkRoleInterviewer,
	"ive": WorkRoleInterviewee,
	"ctb": WorkRoleContributor,
	"oth": WorkRoleOther,
}

var expressionRoleCodes = map[string]ExpressionRole{
	"trl": ExpressionRoleTranslator,
	"edt": ExpressionRoleEditor,
	"abr": ExpressionRoleAbridger,
	"ann": ExpressionRoleAnnotator,
	"cwt": ExpressionRoleCommentatorForWrittenText,
	"nrt": ExpressionRoleNarrator,
	"ctb": ExpressionRoleContributor,
	"oth": ExpressionRoleOther,
}

var manifestationRoleCodes = map[string]ManifestationRole{
	"pbl": ManifestationRolePublisher,
	"edc": ManifestationRoleEditorOfCompilation,
	"com": ManifestationRoleCompiler,
	"win": ManifestationRoleWriterOfIntroduction,
	"wpr": ManifestationRoleWriterOfPreface,
	"aft": ManifestationRoleAuthorOfAfterword,
	"wst": ManifestationRoleWriterOfSupplementaryTextualContent,
	"ill": ManifestationRoleIllustrator,
	"cov": ManifestationRoleCoverDesigner,
	"bkd": ManifestationRoleBookDesigner,
	"pfr": ManifestationRoleProofreader,
	"ctb": ManifestationRoleContributor,
	"oth": ManifestationRoleOther,
}

// RelatorCode returns the MARC relator code of the role.
func (r WorkRole) RelatorCode() string {
	return codeOf(workRoleCodes, r)
}

// RelatorCode returns the MARC relator code of the role.
func (r ExpressionRole) RelatorCode() string {
	return codeOf(expressionRoleCodes, r)
}

// RelatorCode returns the MARC relator code of the role.
func (r ManifestationRole) RelatorCode() string {
	return codeOf(manifestationRoleCodes, r)
}

func codeOf[R comparable](codes map[string]R, role R) string {
	for code, r := range codes {
		if r == role {
			return code
		}
	}
	return ""
}

// Credit is where one role a file declares lands in the catalog: the level it
// attaches to, the role at that level, and the relator code the level has no
// role for, kept so that nothing the file said is lost.
type Credit struct {
	Level       Level
	Role        string
	RelatorCode string
}

// levelUndecidedCodes name roles that belong to the Work in some books and to
// one edition in others: a comic's artist created the work, an illustrated
// edition's illustrator did not.
var levelUndecidedCodes = map[string]bool{
	"ill": true,
	"art": true,
	"pht": true,
	"clr": true,
	"ctb": true,
	"oth": true,
}

// CreditFor places a MARC relator code. A file only hints at the level by
// listing the agent as a Dublin Core creator, primarily responsible for the
// resource, or as a contributor. Files mark an anthology's compiler as
// editor, so an editor of a file that names no author compiled the edition
// rather than edited a text.
func CreditFor(code string, creator, fileHasAuthor bool) Credit {
	if code == "edt" {
		if fileHasAuthor {
			return Credit{Level: LevelExpression, Role: string(ExpressionRoleEditor)}
		}
		return Credit{Level: LevelManifestation, Role: string(ManifestationRoleEditorOfCompilation)}
	}
	if !levelUndecidedCodes[code] {
		if role, ok := workRoleCodes[code]; ok {
			return Credit{Level: LevelWork, Role: string(role)}
		}
		if role, ok := expressionRoleCodes[code]; ok {
			return Credit{Level: LevelExpression, Role: string(role)}
		}
		if role, ok := manifestationRoleCodes[code]; ok {
			return Credit{Level: LevelManifestation, Role: string(role)}
		}
	}
	if creator {
		if role, ok := workRoleCodes[code]; ok {
			return Credit{Level: LevelWork, Role: string(role)}
		}
		return Credit{Level: LevelWork, Role: string(WorkRoleContributor), RelatorCode: code}
	}
	if role, ok := manifestationRoleCodes[code]; ok {
		return Credit{Level: LevelManifestation, Role: string(role)}
	}
	return Credit{Level: LevelManifestation, Role: string(ManifestationRoleContributor), RelatorCode: code}
}
