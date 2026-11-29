package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestExhaustedReviewEscalation(t *testing.T) {
	localGitOnly(t)
	for _, scenario := range []struct {
		name, status, reason string
		authorized, focused  bool
	}{
		{"no fix", "changes_requested", "no final remediation", true, false},
		{"empty fix", "blocked", "final tree is unchanged", true, false},
		{"changed history", "blocked", "original review history has changed", true, false},
		{"dropped finding", "blocked", "checkpoint does not match terminal status", true, false},
		{"disabled prior session", "blocked", "checkpoint does not match terminal status", true, false},
		{"deferred", "unreviewed_final_diff", "--authorize-focused-review", false, false},
		{"preflight failed", "blocked", "preflight refused", true, false},
		{"failed", "changes_requested", "focused review requested changes", true, true},
		{"recurring finding", "changes_requested", "focused review requested changes", true, true},
		{"refused", "blocked", "provider refused", true, true},
		{"wrong verdict SHA", "blocked", "does not match the candidate", true, true},
		{"reused session", "blocked", "reused an existing context", true, true},
		{"approved", "pass", "", true, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			f := testCheckout(t)
			remote, dest := filepath.Join(t.TempDir(), "remote.git"), "refs/heads/delivery"
			fixtureGit(t, f.directory, "clone", "--bare", f.directory, remote)
			fix := func(value string) string {
				fixtureFile(t, filepath.Join(f.directory, "value"), value)
				fixtureGit(t, f.directory, "add", "value")
				fixtureGit(t, f.directory, "commit", "-qm", value)
				return fixtureGit(t, f.directory, "rev-parse", "HEAD")
			}
			reviewed := fix("broken")
			turns, gates, preflights := 0, 0, 0
			authorizationPath := filepath.Join(f.evidence, authorizationFile)
			factory := func(time.Duration) (Adapter, error) {
				return testAdapter{
					preflight: func(context.Context) (Evidence, error) {
						preflights++
						if preflights > 1 {
							if _, err := os.Stat(authorizationPath); err != nil {
								t.Fatalf("focused preflight began before authorization was recorded: %v", err)
							}
							if scenario.name == "preflight failed" {
								return nil, errors.New("preflight refused")
							}
						}
						return Evidence{"readOnly": true}, nil
					},
					gate: func() GateResult {
						gates++
						code := 0
						return GateResult{ExitCode: &code}
					},
					run: func(_ context.Context, req TurnRequest) (TurnResult, error) {
						turns++
						if req.Schema == nil {
							t.Fatal("escalation dispatched a writer")
						}
						sha := fixtureGit(t, req.Directory, "rev-parse", "HEAD")
						result := TurnResult{Session: "initial", Model: req.Role.Model, Effort: req.Role.Effort}
						verdict := Evidence{
							"candidate": sha, "verdict": "changes_requested", "previous": []Evidence{},
							"findings": []Evidence{
								{"location": "value", "evidence": "broken", "expected": "fixed", "impact": "incorrect output"},
								{"location": "value", "evidence": "missing newline", "expected": "line ending", "impact": "invalid line"},
							},
						}
						if turns > 1 {
							if !strings.Contains(req.Prompt, "focused") || !strings.Contains(req.Prompt, reviewed) ||
								!strings.Contains(req.Prompt, "F1") || !strings.Contains(req.Prompt, "F2") || sha == reviewed {
								t.Fatalf("unbound focused review: %s", req.Prompt)
							}
							result.Session = "focused"
							previous := []Evidence{
								{"id": "F1", "status": "resolved", "evidence": "verified on final commit"},
								{"id": "F2", "status": "resolved", "evidence": "verified newline"},
							}
							verdict["previous"] = previous
							if scenario.name == "refused" {
								return TurnResult{}, errors.New("provider refused")
							}
							if scenario.name != "failed" {
								verdict["verdict"], verdict["findings"] = "pass", []Evidence{}
							}
							if scenario.name == "recurring finding" {
								verdict["verdict"] = "changes_requested"
								previous[0]["status"], previous[0]["evidence"] = "recurring", "still broken on final commit"
							}
							if scenario.name == "reused session" {
								result.Session = "initial"
							}
							if scenario.name == "wrong verdict SHA" {
								verdict["candidate"] = reviewed
							}
						}
						raw, err := json.Marshal(verdict)
						result.Message = string(raw)
						return result, err
					},
				}, nil
			}
			run := func(want int, reason string, args ...string) {
				t.Helper()
				var out, stderr bytes.Buffer
				if code := runFixtureCLI(context.Background(), args, &out, &stderr, factory); code != want ||
					!strings.Contains(stderr.String(), reason) {
					t.Fatalf("exit = %d, stdout = %q, stderr = %q; want exit %d and %q", code, &out, &stderr, want, reason)
				}
			}
			run(1, "remediation budget exhausted", f.args("--review-first", "--max-remediations", "0")...)
			prior := f
			if status := prior.record(t, "status"); status["status"] != "changes_requested" || status["candidate"] != reviewed {
				t.Fatalf("exhausted run status: %v", status)
			}
			historyPath := filepath.Join(prior.evidence, "0-review.json")
			readHistory := func() []byte {
				raw, err := os.ReadFile(historyPath)
				if err != nil {
					t.Fatal(err)
				}
				return raw
			}
			history := readHistory()
			final := reviewed
			switch scenario.name {
			case "no fix":
			case "empty fix":
				fixtureGit(t, f.directory, "commit", "--allow-empty", "-qm", "no change")
				final = fixtureGit(t, f.directory, "rev-parse", "HEAD")
			default:
				final = fix("fixed")
			}
			if scenario.name == "changed history" {
				fixtureFile(t, historyPath, "{}")
				history = readHistory()
			}
			checkpointChanged := scenario.name == "dropped finding" || scenario.name == "disabled prior session"
			if checkpointChanged {
				path := filepath.Join(prior.evidence, exhaustionFile)
				var checkpoint exhaustion
				if err := readRecord(path, &checkpoint); err != nil {
					t.Fatal(err)
				}
				if scenario.name == "dropped finding" {
					delete(checkpoint.Registry, "F1")
				} else {
					checkpoint.Sessions["initial"] = false
				}
				raw, err := json.Marshal(checkpoint)
				if err != nil {
					t.Fatal(err)
				}
				fixtureFile(t, path, string(raw))
			}
			f.evidence += "-final"
			extra := []string{"--after-exhaustion", prior.evidence, "--final-candidate", final, "--push", remote, "--delivery-ref", dest}
			if scenario.authorized {
				extra = append(extra, "--authorize-focused-review")
			}
			wantCode, wantTurns, wantPreflights, wantRemote := 1, 1, 1, ""
			consumed := scenario.focused || scenario.name == "preflight failed"
			if consumed {
				wantPreflights++
			}
			if scenario.focused {
				wantTurns++
			}
			if scenario.status == "pass" {
				wantCode, wantRemote = 0, final
			}
			run(wantCode, scenario.reason, f.args(extra...)...)
			status := f.record(t, "status")
			if scenario.name != "changed history" && !checkpointChanged && (status["candidate"] != final ||
				status["previousCandidate"] != reviewed || status["originalMaxRemediations"] != float64(0)) {
				t.Fatalf("missing candidate or budget provenance: %v", status)
			}
			if status["status"] != scenario.status || turns != wantTurns || gates != wantTurns || preflights != wantPreflights ||
				fixtureGit(t, remote, "for-each-ref", "--format=%(objectname)", dest) != wantRemote {
				t.Fatalf("escalation status=%v, turns=%d, gates=%d", status, turns, gates)
			}
			if consumed {
				f.evidence += "-retry"
				run(1, "already consumed", f.args(extra...)...)
				if turns != wantTurns || gates != wantTurns || preflights != wantPreflights {
					t.Fatal("focused budget was reset")
				}
			}
			if !bytes.Equal(history, readHistory()) {
				t.Fatal("prior review was overwritten")
			}
			if status := prior.record(t, "status"); status["status"] != "changes_requested" || status["candidate"] != reviewed {
				t.Fatalf("prior verdict was overwritten: %v", status)
			}
			if _, err := os.Stat(authorizationPath); consumed != (err == nil) {
				t.Fatalf("unexpected authorization marker: %v", err)
			}
			if fixtureGit(t, f.directory, "rev-parse", "HEAD") != final {
				t.Fatal("workflow changed the local candidate")
			}
		})
	}
}
