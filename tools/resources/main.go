// Build Windows resources on the host before cross-compiling the application.
package main

import (
	"image/png"
	"os"

	"github.com/tc-hib/winres"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func main() {
	f, err := os.Open("tools/resources/logo.png")
	check(err)
	img, err := png.Decode(f)
	check(err)
	check(f.Close())
	ico, err := winres.NewIconFromResizedImage(img, []int{256, 128, 64, 48, 32, 24, 16})
	check(err)
	var resources winres.ResourceSet
	check(resources.SetIcon(winres.ID(1), ico))
	resources.SetManifest(winres.AppManifest{Description: "EdgeDeck", Compatibility: winres.Win10AndAbove, UseCommonControlsV6: true, DPIAwareness: winres.DPIAware})
	for _, arch := range []winres.Arch{winres.ArchAMD64, winres.ArchARM64} {
		out, err := os.Create("deck_windows_" + string(arch) + ".syso")
		check(err)
		check(resources.WriteObject(out, arch))
		check(out.Close())
	}
}
