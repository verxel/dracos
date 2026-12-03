package server

import (
	"time"

	"github.com/verxel/dracos/agent"
	"github.com/verxel/dracos/db"
)

// Server-side resolution of the retry policy; see docs/llm-retry-design.md. Of the five layers:
//   - Connection setup / empty response / same-provider safe window "follow the endpoint" and can be overridden per LLM profile
//     (a blank field in a profile inherits the global value, and a blank global value uses the built-in default);
//   Circuit breaker / intent rerun are process-wide, with only one global copy.
//
// The global policy is one settings row read from the DB; all call sites are on low-frequency paths (building a provider, work wrap-up,
// saving a profile), so another cache layer is not worthwhile; the breaker parameters are the exception — read on every failure path, so
// applyRetryPolicy pushes them into the Registry for storage.

// retryPolicy reads the global policy; a nil DB yields the zero policy (all
// layers on their built-in defaults).
func (s *Server) retryPolicy() db.LLMRetryPolicy {
	if s.m == nil || s.m.pg == nil {
		return db.LLMRetryPolicy{}
	}
	return s.m.pg.LLMRetryPolicy()
}

// resolveRetry layers one profile's override on top of the global policy and
// converts the result into the form agent.Config carries. Rules combine field by
// field, so a profile that only pins an interval still inherits the global count.
func resolveRetry(o db.RetryOverride, pol db.LLMRetryPolicy) agent.RetryConfig {
	connect := o.Connect.Or(pol.Connect)
	empty := o.Empty.Or(pol.Empty)
	stream := o.Stream.Or(pol.Stream)
	return agent.RetryConfig{
		// Counts keep their original semantics here: "0 = default / negative = disabled". The SDK's MaxRetries /
		// EmptyResponseRetries are exactly isomorphic, so let the SDK parse them itself.
		ConnectAttempts: connect.Attempts, ConnectInterval: connect.Interval(),
		EmptyAttempts: empty.Attempts, EmptyInterval: empty.Interval(),
		StreamAttempts: stream.Attempts, StreamInterval: stream.Interval(),
	}
}

// applyProfileRetry fills cfg.Retry for a profile read from the DB.
func (s *Server) applyProfileRetry(cfg *agent.Config, p *db.LLMProfile) {
	if p == nil {
		return
	}
	cfg.Retry = resolveRetry(p.Retry, s.retryPolicy())
}

// Default values for the breaker (failover cooldown), matching llmpool's built-ins — overridden here only when the user has configured a value.
// Defaults for intent reruns live in engine.go's modelErrorRetries / modelErrorRetryBackoff.

// applyRetryPolicy pushes the process-wide layers of the policy into the objects
// that consume them on a hot path: the circuit-breaker registry. Called at
// startup and whenever the policy is saved.
func (s *Server) applyRetryPolicy() {
	pol := s.retryPolicy()
	if s.llmHealth != nil {
		s.llmHealth.SetPolicy(pol.Breaker.Attempts, pol.Breaker.Interval())
	}
}

// modelErrorRetryPolicy resolves the intent-level replay knobs (layer ⑤): how
// many times a model_error work is re-run and how long to back off between runs.
func (e *Engine) modelErrorRetryPolicy() (retries int, backoff time.Duration) {
	retries, backoff = modelErrorRetries, modelErrorRetryBackoff
	if e == nil || e.m == nil || e.m.pg == nil {
		return retries, backoff
	}
	rule := e.m.pg.LLMRetryPolicy().Intent
	if rule.Attempts != 0 {
		retries = max(rule.Attempts, 0)
	}
	if d := rule.Interval(); d > 0 {
		backoff = d
	}
	return retries, backoff
}

// emptyTurnNudgeLimit resolves how many empty-turn continuations one work may
// inject (see steerHooks.Stop). It deliberately reuses layer ②'s knob — the "empty response
// retry count": the two are two means to the same end. The SDK layer handles "not a single content block", by
// resending the exact same request; this layer handles "thinking only, with neither body nor tool calls", by appending an instruction
// that tells the model to continue from its existing thinking (a verbatim replay is useless for this kind of idle turn caused by the context shape). The emptiness criteria
// differ because the SDK goes by "whether any event was yielded" and a thinking delta is itself an event — but when a user configures
// "empty response retry count", what they mean is "try again when the model produced no substantive content", so the two layers share one count
// to match that mental model.
//
// Read the global policy rather than a profile override: a run may switch profiles mid-flight due to failover, and this
// is a total budget for the whole intent, which must not change with the endpoint. The semantics mirror the SDK's emptyRetries():
// 0 = default defaultEmptyTurnNudges; -1 (negative) = disable empty-turn continuation; >0 = use that value.
func (e *Engine) emptyTurnNudgeLimit() int {
	if e == nil || e.m == nil || e.m.pg == nil {
		return defaultEmptyTurnNudges
	}
	switch n := e.m.pg.LLMRetryPolicy().Empty.Attempts; {
	case n == 0:
		return defaultEmptyTurnNudges
	case n < 0:
		return 0
	default:
		return n
	}
}
