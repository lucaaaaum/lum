package handlers

import (
	"bytes"
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/google/uuid"
	"golang.org/x/text/language"

	"lum/ent"
	"lum/ent/agent"
	appdocuments "lum/internal/application/documents"
	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/domain/catalog"
)

// CatalogHandler serves the catalog: Manifestations, Works, Expressions and
// Agents. A user sees a record only through a Document they may see, and a
// record they may not see is 404, as if it did not exist.
type CatalogHandler struct {
	uow        *uow.Manager
	configured system.Configured
	// enqueueProfileLookup schedules the lookup of an Agent's profile in the
	// external sources, in the unit of work's transaction.
	enqueueProfileLookup func(context.Context, uuid.UUID) error
}

func NewCatalogHandler(uow *uow.Manager, configured system.Configured, enqueueProfileLookup func(context.Context, uuid.UUID) error) *CatalogHandler {
	return &CatalogHandler{uow: uow, configured: configured, enqueueProfileLookup: enqueueProfileLookup}
}

type SearchQuery struct {
	Q string `query:"q" maxLength:"500" doc:"Text found in the title or name, ignoring case, accents and punctuation"`
}

type AgentQuery struct {
	AgentId string `query:"agent_id" format:"uuid" doc:"Only records this agent contributed to, at this record's own level"`
}

type ListManifestationsRequest struct {
	PageRequest
	SearchQuery
	AgentQuery
	WorkId       string `query:"work_id" format:"uuid" doc:"Only editions of this work"`
	ExpressionId string `query:"expression_id" format:"uuid" doc:"Only editions of this expression"`
	Role         string `query:"role" enum:"publisher,editor_of_compilation,compiler,writer_of_introduction,writer_of_preface,author_of_afterword,writer_of_supplementary_textual_content,illustrator,cover_designer,book_designer,proofreader,contributor,other" doc:"Only editions with a contribution in this role (by agent_id, when given)"`
}

type ListWorksRequest struct {
	PageRequest
	SearchQuery
	AgentQuery
	Role string `query:"role" enum:"author,adapter,illustrator,artist,colorist,photographer,cartographer,interviewer,interviewee,contributor,other" doc:"Only works with a contribution in this role (by agent_id, when given)"`
}

type ListExpressionsRequest struct {
	PageRequest
	SearchQuery
	AgentQuery
	WorkId   string `query:"work_id" format:"uuid" doc:"Only expressions of this work"`
	Role     string `query:"role" enum:"translator,editor,abridger,annotator,commentator_for_written_text,narrator,contributor,other" doc:"Only expressions with a contribution in this role (by agent_id, when given)"`
	Language string `query:"language" maxLength:"35" doc:"Only expressions in this language (BCP 47), such as pt-BR"`
}

type ListAgentsRequest struct {
	PageRequest
	SearchQuery
	Kind string `query:"kind" enum:"person,family,organization,meeting,jurisdiction" doc:"Only agents of this class (BIBFRAME)"`
}

type CatalogPath struct {
	Id uuid.UUID `path:"id" doc:"Unique identifier of the record (UUIDv7)"`
}

type CatalogPageRequest struct {
	CatalogPath
	PageRequest
}

type ManifestationResponse struct {
	Body *appdocuments.ManifestationDto
}

type WorkResponse struct {
	Body *appdocuments.WorkDto
}

type ExpressionResponse struct {
	Body *appdocuments.ExpressionDto
}

type AgentResponse struct {
	Body *appdocuments.AgentDto
}

type AgentProfileResponse struct {
	Body *appdocuments.AgentProfileDto
}

func (h *CatalogHandler) MapEndpoints(api huma.API) {
	h.mapManifestations(api)
	h.mapWorks(api)
	h.mapExpressions(api)
	h.mapAgents(api)
}

func (h *CatalogHandler) mapManifestations(api huma.API) {
	read := h.readRouter(api, "/manifestations", "Manifestations")
	get(read, "", h.ListManifestations, describe("Lists the manifestations (editions) the user sees, sorted by title. q also matches an ISBN however it is written."))
	get(read, "/{id}", h.GetManifestation)
}

func (h *CatalogHandler) readRouter(api huma.API, prefix, tag string) router {
	read, _ := h.routers(api, prefix, tag)
	return read
}

func (h *CatalogHandler) routers(api huma.API, prefix, tag string) (router, router) {
	group := huma.NewGroup(api, prefix)
	group.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, tag)
	})
	return newReadWriteRouters(group, h.uow)
}

func describe(description string) func(*huma.Operation) {
	return func(o *huma.Operation) {
		o.Description = description
	}
}

func (h *CatalogHandler) ListManifestations(ctx context.Context, request *ListManifestationsRequest) (*PageResponse[*appdocuments.ManifestationDto], error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	filter := appdocuments.ManifestationFilter{
		Query:        request.Q,
		WorkId:       optionalId(request.WorkId),
		ExpressionId: optionalId(request.ExpressionId),
		AgentId:      optionalId(request.AgentId),
		Role:         catalog.ManifestationRole(request.Role),
	}
	items, total, err := appdocuments.ListManifestations(ctx, client, viewer.ID, filter, request.page())
	return pageOf(items, total, err, appdocuments.ManifestationFromEntity)
}

func viewerAndClient(ctx context.Context) (*ent.User, *ent.Client, error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, nil, err
	}
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, nil, err
	}
	return viewer, client, nil
}

// optionalId reads a query parameter Huma has already validated as a UUID.
func optionalId(value string) *uuid.UUID {
	if value == "" {
		return nil
	}
	id := uuid.MustParse(value)
	return &id
}

func pageOf[E, D any](items []E, total int, err error, toDto func(E) D) (*PageResponse[D], error) {
	if err != nil {
		return nil, err
	}
	dtos := make([]D, len(items))
	for i, item := range items {
		dtos[i] = toDto(item)
	}
	return &PageResponse[D]{Body: PageBody[D]{TotalCount: total, Items: dtos}}, nil
}

func (h *CatalogHandler) GetManifestation(ctx context.Context, request *CatalogPath) (*ManifestationResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	found, err := appdocuments.GetManifestation(ctx, client, viewer.ID, request.Id)
	if err != nil {
		return nil, notFound(err, "Manifestation not found")
	}
	return &ManifestationResponse{Body: appdocuments.ManifestationFromEntity(found)}, nil
}

func notFound(err error, message string) error {
	if ent.IsNotFound(err) {
		return huma.Error404NotFound(message)
	}
	return err
}

func (h *CatalogHandler) mapWorks(api huma.API) {
	read := h.readRouter(api, "/works", "Works")
	get(read, "", h.ListWorks, describe("Lists the works the user sees, sorted by title. q also matches the titles of their expressions, such as a translated title."))
	get(read, "/{id}", h.GetWork)
	get(read, "/{id}/expressions", h.ListExpressionsOfWork, describe("Lists the expressions of a work the user sees, by language and date."))
}

func (h *CatalogHandler) ListWorks(ctx context.Context, request *ListWorksRequest) (*PageResponse[*appdocuments.WorkDto], error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	filter := appdocuments.WorkFilter{
		Query:   request.Q,
		AgentId: optionalId(request.AgentId),
		Role:    catalog.WorkRole(request.Role),
	}
	items, total, err := appdocuments.ListWorks(ctx, client, viewer.ID, filter, request.page())
	return pageOf(items, total, err, appdocuments.WorkFromEntity)
}

func (h *CatalogHandler) GetWork(ctx context.Context, request *CatalogPath) (*WorkResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	found, err := appdocuments.GetWork(ctx, client, viewer.ID, request.Id)
	if err != nil {
		return nil, notFound(err, "Work not found")
	}
	return &WorkResponse{Body: appdocuments.WorkFromEntity(found)}, nil
}

func (h *CatalogHandler) ListExpressionsOfWork(ctx context.Context, request *CatalogPageRequest) (*PageResponse[*appdocuments.ExpressionDto], error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	items, total, err := appdocuments.ListExpressionsOfWork(ctx, client, viewer.ID, request.Id, request.page())
	return pageOf(items, total, notFound(err, "Work not found"), appdocuments.ExpressionFromEntity)
}

func (h *CatalogHandler) mapExpressions(api huma.API) {
	read := h.readRouter(api, "/expressions", "Expressions")
	get(read, "", h.ListExpressions, describe("Lists the expressions the user sees, sorted by their work's title, then by language, so the translations of a work stay together. q also matches the work's title."))
	get(read, "/{id}", h.GetExpression)
}

func (h *CatalogHandler) ListExpressions(ctx context.Context, request *ListExpressionsRequest) (*PageResponse[*appdocuments.ExpressionDto], error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	tag, err := canonicalLanguage(request.Language)
	if err != nil {
		return nil, err
	}
	filter := appdocuments.ExpressionFilter{
		Query:    request.Q,
		WorkId:   optionalId(request.WorkId),
		AgentId:  optionalId(request.AgentId),
		Role:     catalog.ExpressionRole(request.Role),
		Language: tag,
	}
	items, total, err := appdocuments.ListExpressions(ctx, client, viewer.ID, filter, request.page())
	return pageOf(items, total, err, appdocuments.ExpressionFromEntity)
}

// Languages are stored as canonical BCP 47 tags, and hooks only run on
// writes, so the filter must be canonical too.
func canonicalLanguage(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	tag, err := language.Parse(value)
	if err != nil {
		return "", huma.Error422UnprocessableEntity("language must be a BCP 47 tag", err)
	}
	return tag.String(), nil
}

func (h *CatalogHandler) GetExpression(ctx context.Context, request *CatalogPath) (*ExpressionResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	found, err := appdocuments.GetExpression(ctx, client, viewer.ID, request.Id)
	if err != nil {
		return nil, notFound(err, "Expression not found")
	}
	return &ExpressionResponse{Body: appdocuments.ExpressionFromEntity(found)}, nil
}

func (h *CatalogHandler) mapAgents(api huma.API) {
	read, write := h.routers(api, "/agents", "Agents")
	get(read, "", h.ListAgents, describe("Lists the agents the user sees: those credited on a record the user sees, and those related to them. Sorted by sort name, or name. q also matches variant names."))
	get(read, "/{id}", h.GetAgent)
	get(read, "/{id}/names", h.ListAgentNames, describe("Lists the variant names of an agent (MARC 4XX)."))
	get(read, "/{id}/relations", h.ListAgentRelations, describe("Lists the relations of an agent in both directions, read as <source> <type> <target>, leaving out agents the user does not see."))
	get(write, "/{id}/profile", h.GetAgentProfile, describe("The agent's portrait, biographies and quotes, as external sources know them, each with the credit its license asks for. The first request schedules the lookup and answers pending; ask again until the status changes. Only persons are looked up."))
	get(read, "/{id}/portrait", h.GetAgentPortrait, portraitResponses)
}

func (h *CatalogHandler) ListAgents(ctx context.Context, request *ListAgentsRequest) (*PageResponse[*appdocuments.AgentDto], error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	filter := appdocuments.AgentFilter{Query: request.Q, Kind: agent.Kind(request.Kind)}
	items, total, err := appdocuments.ListAgents(ctx, client, viewer.ID, filter, request.page())
	return pageOf(items, total, err, appdocuments.AgentFromEntity)
}

func (h *CatalogHandler) GetAgent(ctx context.Context, request *CatalogPath) (*AgentResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	found, err := appdocuments.GetAgent(ctx, client, viewer.ID, request.Id)
	if err != nil {
		return nil, notFound(err, "Agent not found")
	}
	return &AgentResponse{Body: appdocuments.AgentFromEntity(found)}, nil
}

func (h *CatalogHandler) ListAgentNames(ctx context.Context, request *CatalogPageRequest) (*PageResponse[*appdocuments.AgentNameDto], error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	items, total, err := appdocuments.ListAgentNames(ctx, client, viewer.ID, request.Id, request.page())
	return pageOf(items, total, notFound(err, "Agent not found"), appdocuments.AgentNameFromEntity)
}

func (h *CatalogHandler) ListAgentRelations(ctx context.Context, request *CatalogPageRequest) (*PageResponse[*appdocuments.AgentRelationDto], error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	items, total, err := appdocuments.ListAgentRelations(ctx, client, viewer.ID, request.Id, request.page())
	return pageOf(items, total, notFound(err, "Agent not found"), appdocuments.AgentRelationFromEntity)
}

// GetAgentProfile runs in a write unit because the first request for a
// profile schedules its lookup.
func (h *CatalogHandler) GetAgentProfile(ctx context.Context, request *CatalogPath) (*AgentProfileResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	profile, err := appdocuments.GetAgentProfile(ctx, client, viewer.ID, request.Id)
	if err != nil {
		return nil, notFound(err, "Agent not found")
	}
	if profile != nil {
		return &AgentProfileResponse{Body: appdocuments.AgentProfileFromEntity(profile)}, nil
	}
	settings, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, err
	}
	lookups := len(settings.AgentSources) > 0
	if lookups {
		if err := h.enqueueProfileLookup(ctx, request.Id); err != nil {
			return nil, err
		}
	}
	return &AgentProfileResponse{Body: appdocuments.UnknownAgentProfile(lookups)}, nil
}

func portraitResponses(o *huma.Operation) {
	o.Description = "The agent's portrait, an image lum keeps from the source that knew them. Answers 404 when it has none. Supports conditional requests (RFC 9110)."
	binary := &huma.Schema{Type: "string", Format: "binary"}
	content := map[string]*huma.MediaType{}
	for _, mediaType := range []string{"image/jpeg", "image/png", "image/webp", "image/gif"} {
		content[mediaType] = &huma.MediaType{Schema: binary}
	}
	o.Responses = map[string]*huma.Response{
		"200": {Description: "The image", Content: content},
		"304": {Description: "The cached copy, whose ETag the request sent, is current"},
	}
}

// GetAgentPortrait sends the portrait with its digest as a strong ETag, and
// every request still reaches the server, which checks that the user may
// still see the agent.
func (h *CatalogHandler) GetAgentPortrait(ctx context.Context, request *CatalogPath) (*ContentResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	portrait, err := appdocuments.GetAgentPortrait(ctx, client, viewer.ID, request.Id)
	if err != nil {
		return nil, notFound(err, "The agent has no portrait")
	}
	return &ContentResponse{Body: func(ctx huma.Context) {
		r, w := humago.Unwrap(ctx)
		w.Header().Set("Content-Type", portrait.MediaType)
		w.Header().Set("ETag", `"`+portrait.Sha256+`"`)
		w.Header().Set("Cache-Control", "private, no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(portrait.Content))
	}}, nil
}
