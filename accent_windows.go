package main

import (
	"fmt"
	"golang.org/x/sys/windows/registry"
)

func init() {
	accent = func() string {
		k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Explorer\Accent`, registry.QUERY_VALUE)
		if err != nil {
			return ""
		}
		defer k.Close()
		rgb, _, err := k.GetIntegerValue("AccentColorMenu")
		if err != nil {
			// The middle RGBX swatch is the base accent on Windows 10/11.
			palette, _, e := k.GetBinaryValue("AccentPalette")
			if e == nil && len(palette) >= 16 {
				return fmt.Sprintf("#%x", palette[12:15])
			}
			return ""
		}
		return fmt.Sprintf("#%02x%02x%02x", byte(rgb), byte(rgb>>8), byte(rgb>>16))
	}
}
