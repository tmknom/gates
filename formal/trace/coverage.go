package main

import (
	"fmt"
	"slices"
)

// strongLevels are the Levels of a strong norm, which GATES follows unless it
// does not apply. recommendedLevels are the Levels of a recommended norm,
// which GATES may also choose not to follow. A clause of another Level lets
// GATES choose freely or imposes no duty.
var (
	strongLevels      = []string{"MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT"}
	recommendedLevels = []string{"SHOULD", "SHOULD NOT", "RECOMMENDED", "NOT RECOMMENDED"}
)

// uncoveredStrongNorms reports a strong or recommended norm of a GATES role
// that no Satisfies row and no table that may hold it lists, a clause listed
// in more than one of a Satisfies or Narrows row, the table of standard
// clauses not applied, and the table of standard clauses not followed, and a
// clause in a table that may not hold it. A Narrows row alone does not cover
// a norm, because only a Satisfies row needs a check that GATES follows the
// clause. Only a recommended norm may be in the table of clauses not
// followed, because GATES follows every strong norm that applies to it.
func (l *links) uncoveredStrongNorms() []finding {
	if len(l.actors) == 0 {
		return []finding{{path: actorsDocument, line: 1, message: "no list of the Actors that are GATES roles"}}
	}
	strong := make(map[string]bool)
	recommended := make(map[string]bool)
	for _, d := range l.definitions {
		if !isStandardClause(d.id) || !slices.Contains(l.actors, d.fields["Actor"]) {
			continue
		}
		strong[d.id] = slices.Contains(strongLevels, d.fields["Level"])
		recommended[d.id] = slices.Contains(recommendedLevels, d.fields["Level"])
	}
	related := make(map[string]bool)
	satisfied := make(map[string]bool)
	for _, r := range l.relations {
		if r.kind == satisfies || r.kind == narrows {
			related[r.clause] = true
		}
		if r.kind == satisfies {
			satisfied[r.clause] = true
		}
	}
	var findings []finding
	report := func(o occurrence, message string) {
		findings = append(findings, finding{path: o.path, line: o.line, message: o.id + " " + message})
	}
	notApplied := make(map[string]bool)
	for _, n := range l.notApplied {
		notApplied[n.id] = true
		switch {
		case related[n.id]:
			report(n, "is in the table of standard clauses not applied and in a Satisfies or Narrows row")
		case !strong[n.id] && !recommended[n.id] && l.isDefined(n.id):
			report(n, "in the table of standard clauses not applied is not a strong or recommended norm of a GATES role")
		}
	}
	notFollowed := make(map[string]bool)
	for _, n := range l.notFollowed {
		notFollowed[n.id] = true
		switch {
		case related[n.id]:
			report(n, "is in the table of standard clauses not followed and in a Satisfies or Narrows row")
		case notApplied[n.id]:
			report(n, "is in both the table of standard clauses not followed and the table of standard clauses not applied")
		case !recommended[n.id] && l.isDefined(n.id):
			report(n, "in the table of standard clauses not followed is not a recommended norm of a GATES role")
		}
	}
	for _, d := range l.definitions {
		switch {
		case strong[d.id] && !satisfied[d.id] && !notApplied[d.id]:
			report(d.occurrence, "is a strong norm of a GATES role, but no Satisfies row and no table of standard clauses not applied lists it")
		case recommended[d.id] && !satisfied[d.id] && !notApplied[d.id] && !notFollowed[d.id]:
			report(d.occurrence, "is a recommended norm of a GATES role, but no Satisfies row and no table of standard clauses not applied or not followed lists it")
		}
	}
	return findings
}

func (l *links) isDefined(id string) bool {
	return slices.ContainsFunc(l.definitions, func(d definition) bool { return d.id == id })
}

// formalizationFindings reports a clause or a GOJ that a model neither
// formalizes nor marks unformalized, or does both. An Unconfirmed GitHub
// clause takes neither, because a model leaves what GitHub has not settled
// unconstrained.
func (l *links) formalizationFindings() []finding {
	formalized := l.idsInModels(formalizes)
	unformalizedIDs := l.idsInModels(unformalized)
	var findings []finding
	report := func(d definition, message string) {
		findings = append(findings, finding{path: d.path, line: d.line, message: d.id + " " + message})
	}
	for _, d := range l.definitions {
		if !isClause(d.id) && !isGOJ(d.id) {
			continue
		}
		f, u := formalized[d.id], unformalizedIDs[d.id]
		switch {
		case isGitHubClause(d.id) && d.fields["Evidence"] == "Unconfirmed":
			if f || u {
				report(d, "is Unconfirmed, so it takes neither trace:formalizes nor trace:unformalized")
			}
		case f && u:
			report(d, "has both trace:formalizes and trace:unformalized")
		case !f && !u:
			report(d, "has neither trace:formalizes nor trace:unformalized")
		}
	}
	return findings
}

// unexampledFormalizations reports a formalized standard clause that no
// trace:examples lists, and a trace:examples that lists a clause without
// trace:formalizes. A mistranscribed standard predicate would let a check
// expecting no counterexample pass against a wrong reading of the clause, and
// the GATES-layer checks take the standard layer as correct, so only examples
// whose verdicts come from the clause can catch it.
func (l *links) unexampledFormalizations() []finding {
	formalized := l.idsInModels(formalizes)
	exemplified := l.idsInModels(examples)
	var findings []finding
	for _, d := range l.definitions {
		if isStandardClause(d.id) && formalized[d.id] && !exemplified[d.id] {
			findings = append(findings, finding{path: d.path, line: d.line, message: d.id + " has trace:formalizes but no trace:examples lists it"})
		}
	}
	for _, a := range l.annotations {
		if a.kind != examples {
			continue
		}
		for _, id := range a.ids {
			// An ID that is not a standard clause is already reported by the annotation parser.
			if isStandardClause(id) && !formalized[id] {
				findings = append(findings, finding{path: a.path, line: a.line, message: fmt.Sprintf("trace:examples lists %s, which has no trace:formalizes", id)})
			}
		}
	}
	return findings
}

// idsInModels returns the IDs that the annotations of kind in a model list.
func (l *links) idsInModels(kind annotationKind) map[string]bool {
	ids := make(map[string]bool)
	for _, a := range l.annotations {
		if a.kind == kind && a.inModel() {
			for _, id := range a.ids {
				ids[id] = true
			}
		}
	}
	return ids
}
