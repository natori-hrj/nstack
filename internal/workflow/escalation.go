package workflow

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"
)

const (
	exhaustionFile    = "review-exhaustion.json"
	authorizationFile = "focused-review-authorization.json"
)

// This private checkpoint is only written after the last permitted standard
// review returns new findings and confirms all earlier findings are resolved.
type exhaustion struct {
	Evidence, Repo, Adapter, Base, Candidate string
	MaxRemediations                          int
	ReviewFirst                              bool
	BriefSHA256, HistorySHA256               [sha256.Size]byte
	Gate                                     []string
	Reviewer                                 Role
	Registry                                 findingRegistry
	Sessions                                 map[string]bool
}

func (w *workflow) recordExhaustion(candidate string) error {
	checkpoint := exhaustion{
		Evidence: w.evidence, Repo: w.repo.directory, Adapter: w.adapter.Name(),
		Base: w.base, Candidate: candidate, MaxRemediations: w.remediations, ReviewFirst: w.mode == reviewFirst,
		BriefSHA256: sha256.Sum256([]byte(w.task)), Gate: w.gate, Reviewer: w.reviewer,
		Registry: w.registry, Sessions: w.sessions,
	}
	history, err := checkpoint.historyDigest()
	if err != nil {
		return fmt.Errorf("cannot read original review history: %w", err)
	}
	checkpoint.HistorySHA256 = history
	path := filepath.Join(w.evidence, exhaustionFile)
	if err := writeEvidence(path, checkpoint); err != nil {
		return fmt.Errorf("cannot preserve review exhaustion evidence: %w", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("cannot bind review exhaustion evidence: %w", err)
	}
	digest := sha256.Sum256(raw)
	w.outcome["status"], w.outcome["candidate"] = "changes_requested", candidate
	w.outcome["originalMaxRemediations"] = w.remediations
	w.outcome["budgetExhausted"] = true
	w.outcome["exhaustionSHA256"] = hex.EncodeToString(digest[:])
	return errors.New("independent review remediation budget exhausted; delivery remains blocked. " +
		"After a final fix, see --after-exhaustion and --final-candidate for focused verification")
}

func (e exhaustion) historyDigest() ([sha256.Size]byte, error) {
	files := []string{"request.json", "preflight.json"}
	for i := 0; i <= e.MaxRemediations; i++ {
		if i != 0 || !e.ReviewFirst {
			files = append(files, fmt.Sprintf("%d-implementation.json", i))
		}
		files = append(files, fmt.Sprintf("%d-gate.json", i), fmt.Sprintf("%d-review.json", i))
	}
	history := sha256.New()
	for _, name := range files {
		file, err := os.Open(filepath.Join(e.Evidence, name))
		if err != nil {
			return [sha256.Size]byte{}, err
		}
		record := sha256.New()
		_, err = io.Copy(record, file)
		if err := errors.Join(err, file.Close()); err != nil {
			return [sha256.Size]byte{}, err
		}
		history.Write(record.Sum(nil))
	}
	return [sha256.Size]byte(history.Sum(nil)), nil
}

func readRecord(path string, into any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, into)
}

func (w *workflow) loadExhaustion(ctx context.Context) error {
	raw, err := os.ReadFile(filepath.Join(w.afterExhaustion, exhaustionFile))
	if err != nil {
		return fmt.Errorf("original review exhaustion checkpoint unavailable: %w", err)
	}
	var status struct {
		Status, Candidate, ExhaustionSHA256 string
		BudgetExhausted                     bool
	}
	if err := readRecord(filepath.Join(w.afterExhaustion, "status.json"), &status); err != nil {
		return fmt.Errorf("original terminal status unavailable: %w", err)
	}
	digest := sha256.Sum256(raw)
	if status.ExhaustionSHA256 != hex.EncodeToString(digest[:]) {
		return errors.New("original review exhaustion checkpoint does not match terminal status")
	}
	var prior exhaustion
	if err := json.Unmarshal(raw, &prior); err != nil {
		return fmt.Errorf("invalid original review exhaustion checkpoint: %w", err)
	}
	if !status.BudgetExhausted || status.Status != "changes_requested" || status.Candidate != prior.Candidate ||
		!objectID.MatchString(prior.Candidate) || prior.MaxRemediations < 0 || prior.MaxRemediations > 2 ||
		len(prior.Registry) == 0 || len(prior.Sessions) == 0 {
		return errors.New("original evidence does not record an eligible exhausted review")
	}
	if prior.Evidence != w.afterExhaustion || prior.Repo != w.repo.directory || prior.Adapter != w.adapter.Name() ||
		prior.Base != w.base || prior.Reviewer != w.reviewer || !slices.Equal(prior.Gate, w.gate) ||
		prior.BriefSHA256 != sha256.Sum256([]byte(w.task)) {
		return errors.New("escalation must use the original evidence location, checkout, adapter, base, brief, gate and reviewer")
	}
	history, err := prior.historyDigest()
	if err != nil {
		return fmt.Errorf("cannot read original review history: %w", err)
	}
	if history != prior.HistorySHA256 {
		return errors.New("original review history has changed")
	}
	if w.start != w.finalCandidate {
		return errors.New("clean HEAD does not match --final-candidate")
	}
	w.exhausted = &prior
	w.registry, w.sessions = prior.Registry, prior.Sessions
	w.outcome["candidate"] = w.start
	for name, value := range w.escalationRecord() {
		w.outcome[name] = value
	}
	if w.start == prior.Candidate {
		w.outcome["status"] = "changes_requested"
		w.outcome["decision"] = "ineligible"
		return errors.New("no final remediation; the reviewed candidate still requires changes")
	}
	parents, err := w.repo.git(ctx, "show", "-s", "--format=%P", w.start)
	if err != nil {
		return err
	}
	if parents != prior.Candidate {
		return errors.New("final remediation must be a single commit directly on the last reviewed candidate")
	}
	tree, err := w.repo.git(ctx, "rev-parse", w.start+"^{tree}")
	if err != nil {
		return err
	}
	oldTree, err := w.repo.git(ctx, "rev-parse", prior.Candidate+"^{tree}")
	if err != nil {
		return err
	}
	if tree == oldTree {
		w.outcome["decision"] = "ineligible"
		return errors.New("no final remediation; the final tree is unchanged")
	}
	w.outcome["candidateTree"] = tree
	return nil
}

func (w *workflow) escalationRecord() Evidence {
	return Evidence{
		"originalEvidence": w.afterExhaustion, "previousCandidate": w.exhausted.Candidate,
		"previousReviewStatus": "changes_requested", "originalMaxRemediations": w.exhausted.MaxRemediations,
		"focusedReviewBudget": 1, "focusedReviewAuthorized": w.authorizeFocused,
	}
}

func (w *workflow) decideEscalation() error {
	path := filepath.Join(w.afterExhaustion, authorizationFile)
	if _, err := os.Lstat(path); err == nil {
		w.outcome["decision"] = "already_consumed"
		return errors.New("focused review budget already consumed; inspect the original authorization record")
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if !w.authorizeFocused {
		w.outcome["status"] = "unreviewed_final_diff"
		w.outcome["decision"] = "deferred"
		return errors.New("delivery remains blocked; use --authorize-focused-review with a new evidence directory to authorize one focused attempt")
	}
	authorization := w.escalationRecord()
	authorization["candidate"], authorization["candidateTree"] = w.start, w.outcome["candidateTree"]
	authorization["evidence"], authorization["reviewer"] = w.evidence, w.reviewer
	authorization["authorizedAt"] = time.Now().UTC()
	if err := writeEvidence(path, authorization); err != nil {
		if errors.Is(err, os.ErrExist) {
			w.outcome["decision"] = "already_consumed"
			return errors.New("focused review budget already consumed; inspect the original authorization record")
		}
		return fmt.Errorf("cannot record focused review authorization: %w", err)
	}
	w.outcome["decision"] = "authorized"
	w.outcome["reviewStatus"] = "unreviewed_final_diff"
	return nil
}

func (w *workflow) focusedReview(ctx context.Context, scratch string) (string, error) {
	if err := w.runGate(ctx, scratch, 0, w.start); err != nil {
		return "", err
	}
	review, _, err := w.review(ctx, scratch, 0, w.start)
	if err != nil {
		return "", err
	}
	w.outcome["reviewStatus"] = review.Status
	switch review.Status {
	case "pass":
		return w.start, w.deliver(ctx, w.start)
	case "changes_requested":
		w.outcome["status"] = "changes_requested"
		return "", errors.New("focused review requested changes; delivery remains blocked")
	default:
		return "", errors.New("focused review blocked this candidate")
	}
}
