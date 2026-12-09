// Package catalog holds the bibliographic vocabulary shared by the catalog
// entities.
package catalog

// Roles follow the MARC Code List for Relators (Library of Congress): the full
// term in snake_case, with the MARC code beside each value. Each level only
// takes the roles that affect it.

// WorkRole is the part an agent played in creating a Work's content.
type WorkRole string

const (
	WorkRoleAuthor       WorkRole = "author"       // aut
	WorkRoleAdapter      WorkRole = "adapter"      // adp
	WorkRoleIllustrator  WorkRole = "illustrator"  // ill
	WorkRoleArtist       WorkRole = "artist"       // art
	WorkRoleColorist     WorkRole = "colorist"     // clr
	WorkRolePhotographer WorkRole = "photographer" // pht
	WorkRoleCartographer WorkRole = "cartographer" // ctg
	WorkRoleInterviewer  WorkRole = "interviewer"  // ivr
	WorkRoleInterviewee  WorkRole = "interviewee"  // ive
	WorkRoleContributor  WorkRole = "contributor"  // ctb
	WorkRoleOther        WorkRole = "other"        // oth
)

func (WorkRole) Values() []string {
	return []string{
		string(WorkRoleAuthor),
		string(WorkRoleAdapter),
		string(WorkRoleIllustrator),
		string(WorkRoleArtist),
		string(WorkRoleColorist),
		string(WorkRolePhotographer),
		string(WorkRoleCartographer),
		string(WorkRoleInterviewer),
		string(WorkRoleInterviewee),
		string(WorkRoleContributor),
		string(WorkRoleOther),
	}
}

// ExpressionRole is the part an agent played in realizing a specific text.
type ExpressionRole string

const (
	ExpressionRoleTranslator                ExpressionRole = "translator"                   // trl
	ExpressionRoleEditor                    ExpressionRole = "editor"                       // edt
	ExpressionRoleAbridger                  ExpressionRole = "abridger"                     // abr
	ExpressionRoleAnnotator                 ExpressionRole = "annotator"                    // ann
	ExpressionRoleCommentatorForWrittenText ExpressionRole = "commentator_for_written_text" // cwt
	ExpressionRoleNarrator                  ExpressionRole = "narrator"                     // nrt
	ExpressionRoleContributor               ExpressionRole = "contributor"                  // ctb
	ExpressionRoleOther                     ExpressionRole = "other"                        // oth
)

func (ExpressionRole) Values() []string {
	return []string{
		string(ExpressionRoleTranslator),
		string(ExpressionRoleEditor),
		string(ExpressionRoleAbridger),
		string(ExpressionRoleAnnotator),
		string(ExpressionRoleCommentatorForWrittenText),
		string(ExpressionRoleNarrator),
		string(ExpressionRoleContributor),
		string(ExpressionRoleOther),
	}
}

// ManifestationRole is the part an agent played in producing one edition.
type ManifestationRole string

const (
	ManifestationRolePublisher                           ManifestationRole = "publisher"                               // pbl
	ManifestationRoleEditorOfCompilation                 ManifestationRole = "editor_of_compilation"                   // edc
	ManifestationRoleCompiler                            ManifestationRole = "compiler"                                // com
	ManifestationRoleWriterOfIntroduction                ManifestationRole = "writer_of_introduction"                  // win
	ManifestationRoleWriterOfPreface                     ManifestationRole = "writer_of_preface"                       // wpr
	ManifestationRoleAuthorOfAfterword                   ManifestationRole = "author_of_afterword"                     // aft
	ManifestationRoleWriterOfSupplementaryTextualContent ManifestationRole = "writer_of_supplementary_textual_content" // wst
	ManifestationRoleIllustrator                         ManifestationRole = "illustrator"                             // ill
	ManifestationRoleCoverDesigner                       ManifestationRole = "cover_designer"                          // cov
	ManifestationRoleBookDesigner                        ManifestationRole = "book_designer"                           // bkd
	ManifestationRoleProofreader                         ManifestationRole = "proofreader"                             // pfr
	ManifestationRoleContributor                         ManifestationRole = "contributor"                             // ctb
	ManifestationRoleOther                               ManifestationRole = "other"                                   // oth
)

func (ManifestationRole) Values() []string {
	return []string{
		string(ManifestationRolePublisher),
		string(ManifestationRoleEditorOfCompilation),
		string(ManifestationRoleCompiler),
		string(ManifestationRoleWriterOfIntroduction),
		string(ManifestationRoleWriterOfPreface),
		string(ManifestationRoleAuthorOfAfterword),
		string(ManifestationRoleWriterOfSupplementaryTextualContent),
		string(ManifestationRoleIllustrator),
		string(ManifestationRoleCoverDesigner),
		string(ManifestationRoleBookDesigner),
		string(ManifestationRoleProofreader),
		string(ManifestationRoleContributor),
		string(ManifestationRoleOther),
	}
}
