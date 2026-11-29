// Package redact masks repository paths and URLs in log messages.
package redact

import (
	"net/url"
	"regexp"
	"strings"
)

var (
	httpURLPattern    = regexp.MustCompile(`(?i)https?://[^\s"'<>]+`)
	quotedPathPattern = regexp.MustCompile(`"[a-zA-Z0-9_.-]+(?:/[a-zA-Z0-9_.-]+)+"`)
	identifierPattern = regexp.MustCompile(`[a-zA-Z0-9_.-]+(?:%2[fF][a-zA-Z0-9_.-]+)*`)
)

// Repository masks each path segment, keeping its first and last characters
// when it has more than two characters.
func Repository(path string) string {
	var segments []string = strings.Split(path, "/")
	for index, segment := range segments {
		if segment != "" {
			segments[index] = maskSegment(segment)
		}
	}
	return strings.Join(segments, "/")
}

func maskSegment(segment string) string {
	var characters []rune = []rune(segment)
	if len(characters) <= 2 {
		return "***"
	}
	return string(characters[0]) + "***" + string(characters[len(characters)-1])
}

// Error formats an error for logging without changing the underlying error.
func Error(caughtError error, repositoryPaths ...string) string {
	if caughtError == nil {
		return ""
	}
	return Text(caughtError.Error(), repositoryPaths...)
}

// Text masks URLs, quoted paths, and known repository or namespace names
// appearing outside URLs. The regular expression keeps the replacement from
// changing parts of unrelated words when a repository has a short name.
func Text(message string, repositoryPaths ...string) string {
	message = httpURLPattern.ReplaceAllStringFunc(message, maskURL)
	message = quotedPathPattern.ReplaceAllStringFunc(message, func(path string) string {
		return `"` + Repository(path[1:len(path)-1]) + `"`
	})

	var names map[string]struct{} = make(map[string]struct{})
	for _, path := range repositoryPaths {
		for _, name := range strings.Split(path, "/") {
			if name != "" {
				names[strings.ToLower(name)] = struct{}{}
			}
		}
	}
	return identifierPattern.ReplaceAllStringFunc(message, func(identifier string) string {
		// Match URL-escaped project paths even when they are not part of a URL.
		var decoded, _ = url.PathUnescape(identifier)
		var segments []string = strings.Split(decoded, "/")
		for index, segment := range segments {
			segments[index] = maskIdentifier(segment, names)
		}
		var masked string = strings.Join(segments, "/")
		if masked == decoded {
			return identifier
		}
		return masked
	})
}

func maskIdentifier(identifier string, names map[string]struct{}) string {
	if _, exists := names[strings.ToLower(identifier)]; exists {
		return maskSegment(identifier)
	}
	var name string = strings.TrimRight(identifier, ".")
	if _, exists := names[strings.ToLower(name)]; exists {
		return maskSegment(name) + identifier[len(name):]
	}
	if strings.HasSuffix(strings.ToLower(name), ".git") {
		name = name[:len(name)-len(".git")]
		if _, exists := names[strings.ToLower(name)]; exists {
			return maskSegment(name) + identifier[len(name):]
		}
	}
	return identifier
}

// maskURL preserves the server and path shape while omitting credentials,
// the query and the fragment, which can also contain repository names.
func maskURL(rawURL string) string {
	var trimmed string = strings.TrimRight(rawURL, ":,;.)]}")
	var punctuation string = rawURL[len(trimmed):]
	var endpoint, parseError = url.Parse(trimmed)
	if parseError != nil || endpoint.Host == "" {
		return "***" + punctuation
	}
	return endpoint.Scheme + "://" + endpoint.Host + Repository(endpoint.Path) + punctuation
}
