package ciinput

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"gitlab.com/yoni-gofman/monocle/pkg/monorepo"
)

// getPattern matches @get(status=...,type=...) placeholders.
var getPattern = regexp.MustCompile(`^@get\(([^)]*)\)$`)

// paramPattern matches key=value pairs inside @get(...).
var paramPattern = regexp.MustCompile(`(\w+)=(\w+)`)

// TraceEvent contains timing and context for a single resolution.
type TraceEvent struct {
	Placeholder string
	Duration    time.Duration
}

// Resolver replaces @get(...) placeholder strings inside a parsed include
// structure with actual lists of projects returned by the monorepo strategy.
type Resolver struct {
	Strategy monorepo.Strategy
	Opts     monorepo.Options
	// OmitEmpty is the global default for omitempty behaviour.
	// Individual placeholders can override this with omitempty=true/false.
	OmitEmpty bool
	// OnTrace is called after each @get resolution if not nil.
	OnTrace func(TraceEvent)

	traceMu sync.Mutex // guards OnTrace calls from concurrent goroutines
}

// Resolve walks the value produced by rubyhash.Parse (any combination of
// map[string]any, []any, string) and replaces every @get(...) string it finds
// with a []string of project names.  All other values are returned unchanged.
func (r *Resolver) Resolve(v any) (any, error) {
	switch val := v.(type) {
	case string:
		result, _, err := r.resolveEntry(val)
		return result, err

	case []interface{}:
		out := make([]interface{}, 0, len(val))
		for _, item := range val {
			resolved, err := r.Resolve(item)
			if err != nil {
				return nil, err
			}
			out = append(out, resolved)
		}
		return out, nil

	case map[string]interface{}:
		return r.resolveMapParallel(val)

	default:
		// numbers, booleans, nil – pass through untouched
		return v, nil
	}
}

type mapResult struct {
	key   string
	value any
	omit  bool
	err   error
}

// resolveMapParallel resolves all entries of a map concurrently.
func (r *Resolver) resolveMapParallel(m map[string]interface{}) (map[string]interface{}, error) {
	results := make(chan mapResult, len(m))
	var wg sync.WaitGroup

	for k, item := range m {
		wg.Add(1)
		go func(key string, val any) {
			defer wg.Done()
			resolved, omit, err := r.resolveEntry(val)
			results <- mapResult{key: key, value: resolved, omit: omit, err: err}
		}(k, item)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make(map[string]interface{}, len(m))
	for res := range results {
		if res.err != nil {
			return nil, res.err
		}
		if res.omit {
			continue
		}
		out[res.key] = res.value
	}
	return out, nil
}

// resolveEntry resolves v and returns (resolved, shouldOmit, err).
// shouldOmit is true when this is an @get(...) placeholder that:
//   - has omitempty=true (or omitempty=false to opt out of the global default), and
//   - resolved to an empty slice.
//
// shouldOmit is intended for use by the map handler so it can drop the key.
func (r *Resolver) resolveEntry(v any) (any, bool, error) {
	s, ok := v.(string)
	if !ok {
		resolved, err := r.Resolve(v)
		return resolved, false, err
	}

	s = strings.TrimSpace(s)
	if !getPattern.MatchString(s) {
		return s, false, nil
	}

	inner := getPattern.FindStringSubmatch(s)[1]
	params := parseParams(inner)

	// Per-placeholder omitempty overrides the global Resolver default.
	omitIfEmpty := r.OmitEmpty
	if rawVal, ok := params["omitempty"]; ok {
		omitIfEmpty = rawVal == "true" || rawVal == "1"
	}

	result, err := r.resolveGet(s, params)
	if err != nil {
		return nil, false, err
	}

	return result, omitIfEmpty && isEmptySlice(result), nil
}

// resolveGet executes the @get(...) query and returns the project list.
func (r *Resolver) resolveGet(placeholder string, params map[string]string) (any, error) {
	start := time.Now()
	defer func() {
		if r.OnTrace != nil {
			r.traceMu.Lock()
			r.OnTrace(TraceEvent{
				Placeholder: placeholder,
				Duration:    time.Since(start),
			})
			r.traceMu.Unlock()
		}
	}()

	statusStr, ok := params["status"]
	if !ok {
		statusStr = "all"
	}

	var status monorepo.ProjectStatus
	switch strings.ToLower(statusStr) {
	case "affected":
		status = monorepo.StatusAffected
	case "unaffected":
		status = monorepo.StatusUnaffected
	case "all":
		status = monorepo.StatusAll
	default:
		return nil, fmt.Errorf("ciinput: unknown status %q in placeholder %q", statusStr, placeholder)
	}

	opts := r.Opts
	if typeHint, ok := params["type"]; ok {
		opts.TypeHint = typeHint
	}

	projects, err := r.Strategy.GetProjects(status, opts)
	if err != nil {
		return nil, fmt.Errorf("ciinput: strategy error for placeholder %q: %w", placeholder, err)
	}
	return projects, nil
}

// parseParams extracts key=value pairs from the inside of @get(...).
func parseParams(inner string) map[string]string {
	params := make(map[string]string)
	for _, m := range paramPattern.FindAllStringSubmatch(inner, -1) {
		params[m[1]] = m[2]
	}
	return params
}

// isEmptySlice reports whether v is a zero-length slice of any type.
func isEmptySlice(v any) bool {
	switch s := v.(type) {
	case []string:
		return len(s) == 0
	case []interface{}:
		return len(s) == 0
	}
	return false
}
