package surf

import (
	"fmt"

	"github.com/rst0070/web-surfer/pkg/adapter"
	"github.com/rst0070/web-surfer/pkg/types"
	"github.com/rst0070/web-surfer/pkg/usecase"
	"github.com/spf13/cobra"
)

func SurfWebLinks(url string, maxDepth int, maxConcurrency int) []types.WebLink {
	surfer := usecase.BFSSurfer{
		StartUrl:       url,
		MaxDepth:       maxDepth,
		MaxConcurrency: maxConcurrency,
		Crawler:        &adapter.SimpleWebCrawler{},
	}

	return surfer.SurfWeb()
}

func SurfWebLinksStream(url string, maxDepth int, maxConcurrency int) <-chan types.WebLink {
	surfer := usecase.BFSSurfer{
		StartUrl:       url,
		MaxDepth:       maxDepth,
		MaxConcurrency: maxConcurrency,
		Crawler:        &adapter.SimpleWebCrawler{},
	}
	return surfer.SurfWebStream()
}

var SurfCmd = &cobra.Command{
	Use:   "surf <url>",
	Short: "Surf the web",
	Long:  `Surf the web and extract information from it.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		url := args[0]
		fmt.Println("Surfing the web from", url)
		links := SurfWebLinksStream(url, 3, 100)
		for link := range links {
			fmt.Println(*(link.Source), *(link.Target))
		}
	},
}
