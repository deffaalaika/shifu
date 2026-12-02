package reference

import (
	"path/filepath"
	"strings"
)

var langByExt = map[string]string{
	".kt": "kotlin", ".kts": "kotlin", ".java": "java", ".xml": "xml", ".gradle": "groovy",
	".toml": "toml", ".json": "json", ".yaml": "yaml", ".yml": "yaml", ".md": "markdown",
	".swift": "swift", ".go": "go", ".js": "javascript", ".mjs": "javascript", ".cjs": "javascript",
	".ts": "typescript", ".tsx": "tsx", ".jsx": "jsx", ".py": "python", ".rb": "ruby",
	".sh": "bash", ".bash": "bash", ".zsh": "bash", ".sql": "sql", ".html": "html", ".css": "css",
	".scss": "scss", ".properties": "properties", ".dart": "dart", ".m": "objective-c",
	".h": "c", ".c": "c", ".cpp": "cpp", ".rs": "rust", ".php": "php", ".cs": "csharp",
	".vue": "vue", ".svelte": "svelte", ".proto": "protobuf", ".graphql": "graphql",
}

// LangFor guesses the highlighting language of a file from its name.
func LangFor(path string) string {
	if l, ok := langByExt[strings.ToLower(filepath.Ext(path))]; ok {
		return l
	}
	switch filepath.Base(path) {
	case "Dockerfile":
		return "docker"
	case "Gemfile", "Fastfile", "Podfile":
		return "ruby"
	}
	return "text"
}
