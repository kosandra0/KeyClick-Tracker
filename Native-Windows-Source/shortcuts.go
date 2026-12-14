//go:build windows

package main

// v2.6.2: the Start menu entry, a pinned taskbar button and desktop shortcuts take their icon
// from the shortcut, not from the running window. When the logo changes, the chosen logo is
// written to its own .ico file and every shortcut of this program is pointed at it. A new file
// name for each logo also gets past the Windows icon cache, so no restart is needed.

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
)

var shortcutMu sync.Mutex

// buildICO makes an .ico file from PNG images; sizes[i] belongs to images[i].
func buildICO(sizes []int, images [][]byte) []byte {
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, [3]uint16{0, 1, uint16(len(sizes))})
	offset := 6 + 16*len(sizes)
	for i, s := range sizes {
		w := byte(s) // 256 becomes 0, which means 256 in an icon file
		b.Write([]byte{w, w, 0, 0})
		binary.Write(&b, binary.LittleEndian, [2]uint16{1, 32})
		binary.Write(&b, binary.LittleEndian, [2]uint32{uint32(len(images[i])), uint32(offset)})
		offset += len(images[i])
	}
	for _, img := range images {
		b.Write(img)
	}
	return b.Bytes()
}

// writeLogoICO writes the logo id ("" = default) as an .ico file in dir and returns its path.
func writeLogoICO(dir, id string) (string, error) {
	png := logoPNG(id)
	images := make([][]byte, len(iconSizes))
	for i, s := range iconSizes {
		d, err := scaleLogo(png, s)
		if err != nil {
			return "", err
		}
		images[i] = d
	}
	name := "default"
	if id != "" {
		name = strings.TrimSuffix(id, ".png")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "logo-"+name+".ico")
	return path, writeFileSynced(path, buildICO(iconSizes, images))
}

// shortcutScript changes only the shortcuts that start this program. The three values arrive
// through the environment, so no path is ever pasted into the script text.
const shortcutScript = `$w=New-Object -ComObject WScript.Shell
$dirs=@("$env:ProgramData\Microsoft\Windows\Start Menu","$env:APPDATA\Microsoft\Windows\Start Menu",
 "$env:APPDATA\Microsoft\Internet Explorer\Quick Launch\User Pinned",
 [Environment]::GetFolderPath('Desktop'),[Environment]::GetFolderPath('CommonDesktopDirectory'))
$n=0
foreach($f in (Get-ChildItem -LiteralPath $dirs -Recurse -Filter *.lnk -ErrorAction SilentlyContinue)){
 $l=$w.CreateShortcut($f.FullName)
 if($l.TargetPath -ieq $env:KC_EXE -and $l.IconLocation -ine "$env:KC_ICO,0"){$l.IconLocation="$env:KC_ICO,0";$l.Save();$n++}
}
$n`

// syncShortcutIcons points this program's shortcuts at the chosen logo.
func syncShortcutIcons(id string) {
	if testCopy() {
		return
	}
	shortcutMu.Lock()
	defer shortcutMu.Unlock()
	exe, err := os.Executable()
	if err != nil {
		return
	}
	ico, err := writeLogoICO(filepath.Join(dataDir, "Icons"), id)
	if err != nil {
		logLine("shortcut icons: could not write the icon file: " + err.Error())
		return
	}
	c := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", shortcutScript)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	c.Env = append(os.Environ(), "KC_EXE="+exe, "KC_ICO="+ico)
	out, err := c.Output()
	if err != nil {
		logLine("shortcut icons: " + err.Error())
		return
	}
	if n := strings.TrimSpace(string(out)); n != "" && n != "0" {
		logLine("shortcut icons changed: " + n)
		pSHChangeNotify.Call(0x08000000, 0, 0, 0) // SHCNE_ASSOCCHANGED: redraw Explorer's icons
		r := exec.Command("ie4uinit.exe", "-show")
		r.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		_ = r.Run()
	}
}
