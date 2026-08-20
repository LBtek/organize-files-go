package core

import "strings"

// OtherCategory é a pasta que recebe arquivos de extensão desconhecida.
const OtherCategory = "Outros"

// DepDirNames são pastas de dependências que podem ser removidas (opcional).
var DepDirNames = map[string]struct{}{
	"node_modules": {},
	"vendor":       {},
	".gradle":      {},
	".m2":          {},
	"__pycache__":  {},
	".venv":        {},
	"venv":         {},
}

// compoundSuffixes são extensões compostas tratadas como uma unidade.
var compoundSuffixes = []string{".tar.gz", ".tar.bz2", ".tar.xz", ".tar.zst"}

// categories: extensão (minúscula, sem ponto) → categoria.
var categories = map[string]string{
	// imagens
	"jpg": "imagens", "jpeg": "imagens", "png": "imagens", "ico": "imagens",
	"svg": "imagens", "webp": "imagens", "bmp": "imagens", "tif": "imagens",
	"tiff": "imagens", "heic": "imagens", "heif": "imagens", "avif": "imagens",
	"jfif": "imagens", "psd": "imagens", "ai": "imagens", "raw": "imagens",
	"cr2": "imagens", "nef": "imagens", "arw": "imagens",
	"gif": "gifs",
	// documentos
	"pdf": "pdf",
	"txt": "textos", "rtf": "textos", "doc": "textos", "docx": "textos",
	"odt": "textos", "md": "textos", "tex": "textos",
	"epub": "epub", "mobi": "epub", "azw3": "epub",
	// fontes
	"otf": "fontes", "ttf": "fontes", "woff": "fontes", "woff2": "fontes",
	"eot": "fontes",
	// áudio
	"mp3": "audio", "wav": "audio", "flac": "audio", "m4a": "audio",
	"ogg": "audio", "aac": "audio", "opus": "audio", "wma": "audio",
	// vídeo
	"mp4": "vídeo", "mkv": "vídeo", "avi": "vídeo", "mov": "vídeo",
	"webm": "vídeo", "m4v": "vídeo", "flv": "vídeo", "wmv": "vídeo",
	"mts": "vídeo", "m2ts": "vídeo", "3gp": "vídeo",
	// compactados
	"zip": "compactados", "rar": "compactados", "7z": "compactados",
	"gz": "compactados", "tar": "compactados", "bz2": "compactados",
	"xz": "compactados", "tgz": "compactados", "tbz2": "compactados",
	"txz": "compactados", "lz4": "compactados", "zst": "compactados",
	"tar.gz": "compactados", "tar.bz2": "compactados", "tar.xz": "compactados",
	"tar.zst": "compactados",
	// apresentações
	"ppt": "apresentações", "pptx": "apresentações", "odp": "apresentações",
	"key": "apresentações",
	// planilhas
	"csv": "planilhas", "xls": "planilhas", "xlsx": "planilhas",
	"ods": "planilhas",
	// programas e instaladores
	"exe": "programas", "msi": "programas", "deb": "programas",
	"rpm": "programas", "appimage": "programas", "jar": "programas",
	"apk": "apk",
	// específicos
	"torrent": "torrent",
	"iso": "iso", "img": "iso", "dmg": "iso",
	// código-fonte e dados
	"py": "código", "js": "código", "ts": "código", "jsx": "código",
	"tsx": "código", "vue": "código", "svelte": "código", "json": "código",
	"yaml": "código", "yml": "código", "toml": "código", "ini": "código",
	"cfg": "código", "xml": "código", "html": "código", "htm": "código",
	"css": "código", "scss": "código", "sass": "código", "less": "código",
	"rs": "código", "go": "código", "java": "código", "kt": "código",
	"kts": "código", "c": "código", "h": "código", "cpp": "código",
	"hpp": "código", "cs": "código", "php": "código", "rb": "código",
	"lua": "código", "sql": "código", "sh": "código", "bash": "código",
	"zsh": "código", "ps1": "código", "bat": "código", "cmd": "código",
	"ipynb": "código", "lock": "código", "gradle": "código",
}

// FileExtension retorna a extensão normalizada de um nome de arquivo
// (minúscula, sem o ponto). "foto.JPG" → "jpg"; "backup.tar.gz" → "tar.gz";
// "Makefile" → "makefile"; ".bashrc" → "bashrc".
func FileExtension(name string) string {
	lower := strings.ToLower(name)
	for _, suffix := range compoundSuffixes {
		if strings.HasSuffix(lower, suffix) {
			return strings.TrimPrefix(suffix, ".")
		}
	}
	if i := strings.LastIndexByte(lower, '.'); i >= 0 {
		return lower[i+1:]
	}
	return lower
}

// Categorize retorna a categoria de um nome de arquivo, ou "" se desconhecida.
func Categorize(name string) string {
	return categories[FileExtension(name)]
}
