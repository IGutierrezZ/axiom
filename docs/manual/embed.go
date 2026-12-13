// Package manual embebe el manual de usuario interactivo (index.html), las portadas de sus
// vídeos y el manifiesto videos.json. Los MP4 no se embeben: el panel los descarga de GitHub
// cuando la persona lo pide y los verifica contra el manifiesto.
package manual

import "embed"

// Files contiene index.html, videos.json y videos/*.jpg.
//
//go:embed index.html videos.json videos/*.jpg
var Files embed.FS
