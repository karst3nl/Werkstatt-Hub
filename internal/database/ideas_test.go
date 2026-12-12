package database

import (
	"context"
	"errors"
	"testing"
)

func intPointer(value int) *int { return &value }

func ideaTestUsers(t *testing.T, store *Store) (admin, employee, supervisor User) {
	t.Helper()
	admin, _ = bootstrapAdmin(t, store)
	ctx := context.Background()
	var err error
	employee, err = store.CreateUser(ctx, admin.ID, CreateUserInput{Name: "Max", Role: RoleEmployee})
	if err != nil {
		t.Fatal(err)
	}
	supervisor, err = store.CreateUser(ctx, admin.ID, CreateUserInput{Name: "Meister", Role: RoleSupervisor})
	if err != nil {
		t.Fatal(err)
	}
	return admin, employee, supervisor
}

func TestIdeaLifecycle(t *testing.T) {
	store := newTestStore(t)
	admin, employee, supervisor := ideaTestUsers(t, store)
	ctx := context.Background()

	idea, err := store.CreateIdea(ctx, CreateIdeaInput{
		Title: "Ablauf verbessern", Description: "Die Übergabe dauert zu lange.",
		Category: "Arbeitsablauf", AuthorID: employee.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if idea.Status != IdeaStatusNew || idea.Version != 1 || idea.SignatureName != employee.Name ||
		idea.AuthorID != employee.ID || idea.EmployeePriority != nil {
		t.Fatalf("unerwartete Idee: %+v", idea)
	}

	ideas, err := store.ListIdeas(ctx, IdeaFilter{}, IdeaSortUpdated)
	if err != nil {
		t.Fatal(err)
	}
	if len(ideas) != 1 || ideas[0].ID != idea.ID {
		t.Fatalf("Liste = %+v", ideas)
	}

	comment, err := store.AddIdeaComment(ctx, supervisor, idea.ID, "Bitte im Team besprechen.")
	if err != nil {
		t.Fatal(err)
	}
	if comment.SignatureName != supervisor.Name || comment.Body == "" {
		t.Fatalf("unerwarteter Kommentar: %+v", comment)
	}
	idea, comments, err := store.IdeaByID(ctx, idea.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(comments) != 1 || idea.CommentCount != 1 {
		t.Fatalf("Kommentare = %d, Zähler = %d", len(comments), idea.CommentCount)
	}

	if _, err = store.UpdateEmployeePriority(ctx, supervisor, idea.ID, intPointer(4), idea.Version); !errors.Is(err, ErrForbidden) {
		t.Fatalf("Vorgesetzter durfte fremde Mitarbeiter-Prio setzen: %v", err)
	}
	if _, err = store.UpdateEmployeePriority(ctx, admin, idea.ID, intPointer(4), idea.Version); !errors.Is(err, ErrForbidden) {
		t.Fatalf("Admin durfte fremde Mitarbeiter-Prio setzen: %v", err)
	}
	otherEmployee, err := store.CreateUser(ctx, admin.ID, CreateUserInput{Name: "Erika", Role: RoleEmployee})
	if err != nil {
		t.Fatal(err)
	}
	idea, err = store.UpdateEmployeePriority(ctx, otherEmployee, idea.ID, intPointer(4), idea.Version)
	if err != nil {
		t.Fatal(err)
	}
	if idea.EmployeePriority == nil || *idea.EmployeePriority != 4 || idea.Version != 2 {
		t.Fatalf("Mitarbeiter-Prio = %+v", idea)
	}
	if _, err = store.UpdateSupervisorPriority(ctx, employee, idea.ID, intPointer(5), idea.Version); !errors.Is(err, ErrForbidden) {
		t.Fatalf("Mitarbeiter durfte Vorgesetzten-Prio setzen: %v", err)
	}
	idea, err = store.UpdateSupervisorPriority(ctx, supervisor, idea.ID, intPointer(1), idea.Version)
	if err != nil {
		t.Fatal(err)
	}
	if idea.SupervisorPriority == nil || *idea.SupervisorPriority != 1 || idea.Version != 3 {
		t.Fatalf("Vorgesetzten-Prio = %+v", idea)
	}

	if _, err = store.UpdateIdea(ctx, employee, idea.ID, UpdateIdeaInput{
		Title: "Ablauf verbessern", Description: "Neue Beschreibung", Category: "Arbeitsablauf",
		Status: IdeaStatusPlanned, Version: idea.Version,
	}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("Mitarbeiter durfte Status ändern: %v", err)
	}
	idea, err = store.UpdateIdea(ctx, employee, idea.ID, UpdateIdeaInput{
		Title: "Ablauf verbessern", Description: "Neue Beschreibung", Category: "Arbeitsablauf",
		Status: IdeaStatusNew, Version: idea.Version,
	})
	if err != nil {
		t.Fatal(err)
	}
	if idea.Description != "Neue Beschreibung" || idea.Version != 4 {
		t.Fatalf("Textänderung = %+v", idea)
	}
	oldVersion := idea.Version
	idea, err = store.UpdateIdea(ctx, supervisor, idea.ID, UpdateIdeaInput{
		Title: "Ablauf verbessern", Description: "Neue Beschreibung", Category: "Arbeitsablauf",
		Status: IdeaStatusPlanned, Version: idea.Version,
	})
	if err != nil {
		t.Fatal(err)
	}
	if idea.Status != IdeaStatusPlanned || idea.Version != 5 {
		t.Fatalf("Statusänderung = %+v", idea)
	}
	if _, err = store.UpdateIdea(ctx, supervisor, idea.ID, UpdateIdeaInput{
		Title: "Ablauf verbessern", Description: "Neue Beschreibung", Category: "Arbeitsablauf",
		Status: IdeaStatusPlanned, Version: oldVersion,
	}); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("Versionskonflikt: %v", err)
	}

	byCategory, err := store.ListIdeas(ctx, IdeaFilter{Category: "arbeitsablauf"}, IdeaSortUpdated)
	if err != nil || len(byCategory) != 1 {
		t.Fatalf("Kategoriefilter: %v, %d", err, len(byCategory))
	}
	byStatus, err := store.ListIdeas(ctx, IdeaFilter{Status: IdeaStatusPlanned}, IdeaSortUpdated)
	if err != nil || len(byStatus) != 1 {
		t.Fatalf("Statusfilter: %v, %d", err, len(byStatus))
	}
	byPriority, err := store.ListIdeas(ctx, IdeaFilter{EmployeePriority: intPointer(4)}, IdeaSortUpdated)
	if err != nil || len(byPriority) != 1 {
		t.Fatalf("Prioritätsfilter: %v, %d", err, len(byPriority))
	}
	deviation, err := store.ListIdeas(ctx, IdeaFilter{StrongDeviation: true, DeviationThreshold: 3}, IdeaSortUpdated)
	if err != nil || len(deviation) != 1 {
		t.Fatalf("Abweichungsfilter: %v, %d", err, len(deviation))
	}
	categories, err := store.IdeaCategories(ctx)
	if err != nil || len(categories) != 1 || categories[0] != "Arbeitsablauf" {
		t.Fatalf("Kategorien = %v, %v", categories, err)
	}
}

func TestCreateIdeaWithEmployeePriority(t *testing.T) {
	store := newTestStore(t)
	_, employee, _ := ideaTestUsers(t, store)
	idea, err := store.CreateIdea(context.Background(), CreateIdeaInput{
		Title: "Priorisiert", Description: "Direkt mit Priorität.", Category: "Allgemein",
		AuthorID: employee.ID, EmployeePriority: intPointer(3),
	})
	if err != nil {
		t.Fatal(err)
	}
	if idea.EmployeePriority == nil || *idea.EmployeePriority != 3 || idea.Version != 1 {
		t.Fatalf("Priorität bei Anlage = %+v", idea)
	}
}

func TestIdeaValidationAndUnratedFilter(t *testing.T) {
	store := newTestStore(t)
	_, employee, _ := ideaTestUsers(t, store)
	ctx := context.Background()

	if _, err := store.CreateIdea(ctx, CreateIdeaInput{Title: "", Description: "x", Category: "A", AuthorID: employee.ID}); !errors.Is(err, ErrValidation) {
		t.Fatalf("leerer Titel: %v", err)
	}
	if _, err := store.CreateIdea(ctx, CreateIdeaInput{Title: "x", Description: "", Category: "A", AuthorID: employee.ID}); !errors.Is(err, ErrValidation) {
		t.Fatalf("leere Beschreibung: %v", err)
	}
	if _, err := store.CreateIdea(ctx, CreateIdeaInput{Title: "x", Description: "x", Category: "", AuthorID: employee.ID}); !errors.Is(err, ErrValidation) {
		t.Fatalf("leere Kategorie: %v", err)
	}
	if _, err := store.CreateIdea(ctx, CreateIdeaInput{Title: "x", Description: "x", Category: "A", AuthorID: 9999}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unbekannter Ersteller: %v", err)
	}

	idea, err := store.CreateIdea(ctx, CreateIdeaInput{
		Title: "Unbewertet", Description: "Noch keine Priorität.", Category: "Allgemein", AuthorID: employee.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	unrated, err := store.ListIdeas(ctx, IdeaFilter{EmployeeUnrated: true, SupervisorUnrated: true}, IdeaSortUpdated)
	if err != nil || len(unrated) != 1 || unrated[0].ID != idea.ID {
		t.Fatalf("Unbewertet-Filter: %v, %+v", err, unrated)
	}
	if _, err = store.AddIdeaComment(ctx, employee, idea.ID, "   "); !errors.Is(err, ErrValidation) {
		t.Fatalf("leerer Kommentar: %v", err)
	}
	if _, _, err = store.IdeaByID(ctx, 9999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unbekannte Idee: %v", err)
	}
}
