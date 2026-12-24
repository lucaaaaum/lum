package documents

import (
	"context"
	"errors"
	"testing"

	"lum/ent"
	"lum/ent/manifestation"
	"lum/internal/domain/auth"
	documentsdomain "lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

func userNamed(t *testing.T, client *ent.Client, username string, role auth.Role) *ent.User {
	t.Helper()
	return client.User.Create().SetUsername(username).SetRole(role).SaveX(context.Background())
}

func documentOn(t *testing.T, client *ent.Client, m *ent.Manifestation, owner *ent.User) *ent.Document {
	t.Helper()
	ctx := context.Background()
	n := client.File.Query().CountX(ctx)
	digest := []byte("0000000000000000000000000000000000000000000000000000000000000000")
	digest[0] = byte('0' + n)
	f := client.File.Create().SetPath(string(digest)).SetSha256(string(digest)).SetSize(1).SetMediaType("application/pdf").SaveX(ctx)
	create := client.Document.Create().SetFile(f).SetOwner(owner).SetVisibility(sharing.Public)
	if m != nil {
		create.SetManifestation(m)
	}
	return create.SaveX(ctx)
}

func scanned() documentsdomain.Metadata {
	return documentsdomain.Metadata{Titles: []string{"scan_001"}, Identifiers: []documentsdomain.Identifier{{Scheme: "isbn", Value: "9780000000002"}}}
}

func identifyOrFail(t *testing.T, client *ent.Client, d *ent.Document, chosen, file documentsdomain.Metadata, by *ent.User) *ent.Manifestation {
	t.Helper()
	m, err := Identify(context.Background(), client, d, chosen, file, IdentifiableBy(by, sharing.IdentificationOwnerChoice))
	if err != nil {
		t.Fatalf("Identify: %v", err)
	}
	if got := client.Document.GetX(context.Background(), d.ID).ManifestationID; got == nil || *got != m.ID {
		t.Errorf("the document is on %v, want %v", got, m.ID)
	}
	return client.Manifestation.GetX(context.Background(), m.ID)
}

func TestIdentifyReplacesAWrongGuess(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	machado := userNamed(t, client, "machado", auth.RoleMember)
	d := documentOn(t, client, catalogOrFail(t, client, book("Quincas Borba", "Machado de Assis")), machado)

	chosen := domCasmurro("9780000000002")
	chosen.OriginDate = "1899"
	m := identifyOrFail(t, client, d, chosen, documentsdomain.Metadata{}, machado)

	if m.Title != "Dom Casmurro" || workOf(t, m).OriginDate != "1899" {
		t.Errorf("identified as %q, from %q", m.Title, workOf(t, m).OriginDate)
	}
	if n := [3]int{client.Manifestation.Query().CountX(ctx), client.Expression.Query().CountX(ctx), client.Work.Query().CountX(ctx)}; n != [3]int{1, 1, 1} {
		t.Errorf("manifestations, expressions and works = %v, want the wrong ones removed", n)
	}
}

func TestIdentifyRewritesTheRecordOfTheSameEdition(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	machado := userNamed(t, client, "machado", auth.RoleMember)
	wrong := catalogOrFail(t, client, scanned())
	d, copied := documentOn(t, client, wrong, machado), documentOn(t, client, wrong, machado)

	m := identifyOrFail(t, client, d, domCasmurro("9780000000002"), scanned(), machado)

	if m.Title != "Dom Casmurro" {
		t.Errorf("title = %q, want the chosen one", m.Title)
	}
	if got := client.Document.GetX(ctx, copied.ID).ManifestationID; *got != m.ID {
		t.Error("the owner's other copy of the edition did not follow")
	}
	if client.Manifestation.Query().Where(manifestation.ID(wrong.ID)).ExistX(ctx) {
		t.Error("the superseded record is still there")
	}
}

func TestIdentifyNeverChangesTheBookAnotherUserSees(t *testing.T) {
	client := openClient(t)
	machado := userNamed(t, client, "machado", auth.RoleAdmin)
	capitu := userNamed(t, client, "capitu", auth.RoleMember)
	shared := catalogOrFail(t, client, scanned())
	documentOn(t, client, shared, capitu)
	d := documentOn(t, client, nil, machado)

	m := identifyOrFail(t, client, d, domCasmurro("9780000000002"), documentsdomain.Metadata{}, machado)

	if m.ID != shared.ID || m.Title != "scan_001" {
		t.Errorf("identified as %q, want the shared record with its title", m.Title)
	}
	if m.PublicationDate != "1899" {
		t.Errorf("publication date = %q, want what the record lacked filled in", m.PublicationDate)
	}
}

func TestIdentifyLeavesASharedWrongGuessToTheOthers(t *testing.T) {
	client := openClient(t)
	machado := userNamed(t, client, "machado", auth.RoleMember)
	capitu := userNamed(t, client, "capitu", auth.RoleMember)
	shared := catalogOrFail(t, client, book("Quincas Borba", "Machado de Assis"))
	d, hers := documentOn(t, client, shared, machado), documentOn(t, client, shared, capitu)

	identifyOrFail(t, client, d, domCasmurro("9780000000002"), documentsdomain.Metadata{}, machado)

	if got := client.Document.GetX(context.Background(), hers.ID).ManifestationID; got == nil || *got != shared.ID {
		t.Errorf("the other user's document is on %v, want it left on %v", got, shared.ID)
	}
}

func TestIdentifyKeepsTheAccessibilityOfTheEdition(t *testing.T) {
	client := openClient(t)
	machado := userNamed(t, client, "machado", auth.RoleMember)
	file := scanned()
	file.Accessibility = documentsdomain.Accessibility{AccessModes: []string{"textual"}}
	d := documentOn(t, client, nil, machado)
	documentOn(t, client, catalogOrFail(t, client, file), machado)

	m := identifyOrFail(t, client, d, domCasmurro("9780000000002"), documentsdomain.Metadata{}, machado)
	if m.Accessibility.Empty() {
		t.Error("the accessibility of the superseded record was lost")
	}
}

func TestIdentifyNeedsATitle(t *testing.T) {
	client := openClient(t)
	machado := userNamed(t, client, "machado", auth.RoleMember)
	d := documentOn(t, client, nil, machado)
	_, err := Identify(context.Background(), client, d, documentsdomain.Metadata{Titles: []string{"Unknown"}}, documentsdomain.Metadata{}, VisibleTo(machado.ID))
	if !errors.Is(err, ErrNoTitle) {
		t.Errorf("Identify = %v, want ErrNoTitle", err)
	}
}

// The predicate must agree with the rule it stands for.
func TestIdentifiableByFollowsThePolicy(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	admin := userNamed(t, client, "machado", auth.RoleAdmin)
	member := userNamed(t, client, "capitu", auth.RoleMember)
	other := userNamed(t, client, "bentinho", auth.RoleMember)
	docs := []*ent.Document{
		documentOn(t, client, nil, admin),
		documentOn(t, client, nil, member),
		documentOn(t, client, nil, other),
		documentOn(t, client, nil, other).Update().SetOthersMayIdentify(true).SaveX(ctx),
	}
	hidden := documentOn(t, client, nil, other).Update().SetOthersMayIdentify(true).SetVisibility(sharing.Private).SaveX(ctx)

	for _, value := range sharing.IdentificationPolicy("").Values() {
		policy := sharing.IdentificationPolicy(value)
		for _, viewer := range []*ent.User{admin, member} {
			found := map[string]bool{}
			for _, id := range client.Document.Query().Where(IdentifiableBy(viewer, policy)).IDsX(ctx) {
				found[id.String()] = true
			}
			for i, d := range docs {
				if want := policy.Permits(viewer.Role == auth.RoleAdmin, *d.OwnerID == viewer.ID, d.OthersMayIdentify); found[d.ID.String()] != want {
					t.Errorf("%s: %s may identify document %d = %v, want %v", policy, viewer.Username, i, found[d.ID.String()], want)
				}
			}
			if found[hidden.ID.String()] {
				t.Errorf("%s: %s may identify a document they do not see", policy, viewer.Username)
			}
		}
	}
}
