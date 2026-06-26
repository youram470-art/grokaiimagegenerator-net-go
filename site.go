// Package grokaiimagegeneratornet exposes metadata for grokaiimagegenerator.net.
package grokaiimagegeneratornet

// SiteInfo describes the public website and local publishing paths.
type SiteInfo struct {
	Name            string
	Domain          string
	Homepage        string
	Documentation   string
	Package         string
	Repository      string
	LocalRepository string
	ContentPath     string
	AppPath         string
	Focus           string
}

const (
	Name            = "Grok AI Image Generator"
	Domain          = "grokaiimagegenerator.net"
	Homepage        = "https://grokaiimagegenerator.net"
	Documentation   = "https://grokaiimagegenerator.net/docs"
	Package         = "grokaiimagegenerator-net"
	Repository      = "https://github.com/youram470-art/grokaiimagegenerator-net-go"
	LocalRepository = "/Users/mac/Documents/code/grok_nano"
	ContentPath     = "content"
	AppPath         = "src/app"
	Focus           = "Grok-style AI image generation, visual generation pages, and publishing workflows"
)

// Hello returns a small installation check string.
func Hello() string {
	return "hello from grokaiimagegenerator.net"
}

// GetSiteInfo returns metadata for grokaiimagegenerator.net.
func GetSiteInfo() SiteInfo {
	return SiteInfo{
		Name:            Name,
		Domain:          Domain,
		Homepage:        Homepage,
		Documentation:   Documentation,
		Package:         Package,
		Repository:      Repository,
		LocalRepository: LocalRepository,
		ContentPath:     ContentPath,
		AppPath:         AppPath,
		Focus:           Focus,
	}
}
