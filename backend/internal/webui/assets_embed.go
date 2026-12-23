//go:build embed_web

package webui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var embeddedFiles embed.FS

// Assets 返回嵌入的 Vite 生产静态资源文件系统（仅在 -tags embed_web 构建时启用）。
func Assets() (fs.FS, bool) {
	sub, err := fs.Sub(embeddedFiles, "dist")
	if err != nil {
		return nil, false
	}
	return sub, true
}
