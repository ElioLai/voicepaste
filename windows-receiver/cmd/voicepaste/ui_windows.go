//go:build windows

package main

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	appDisplayName = "语贴"

	wmDestroy = 0x0002
	wmClose   = 0x0010
	wmSize    = 0x0005
	wmPaint   = 0x000F
	wmCommand = 0x0111
	wmApp     = 0x8000
	wmTray    = wmApp + 1

	wmLButtonDblClk = 0x0203
	wmLButtonUp     = 0x0202
	wmRButtonUp     = 0x0205
	sizeMinimized   = 1

	wsOverlappedWindow = 0x00CF0000
	wsVisible          = 0x10000000
	wsChild            = 0x40000000
	colorWindow        = 5
	swHide             = 0
	swShow             = 5
	swRestore          = 9
	idcArrow           = 32512
	idiApp             = 32512
	cwUseDefault       = 0x80000000
	windowWidth        = 860
	windowHeight       = 500
	idCopyToken        = 1001
	idSelfTest         = 1003
	idFirewall         = 1004
	idStartup          = 1005
	idExit             = 1007
	idCopyAll          = 1008
	idHideToTray       = 1009

	nimAdd      = 0x00000000
	nimDelete   = 0x00000002
	nifMessage  = 0x00000001
	nifIcon     = 0x00000002
	nifTip      = 0x00000004
	wmSetFont   = 0x0030
	dtLeft      = 0x00000000
	dtCenter    = 0x00000001
	dtVCenter   = 0x00000004
	dtSingle    = 0x00000020
	opaque      = 2
	transparent = 1
)

var (
	uiKernel32 = syscall.NewLazyDLL("kernel32.dll")
	uiUser32   = syscall.NewLazyDLL("user32.dll")
	uiShell32  = syscall.NewLazyDLL("shell32.dll")
	uiGDI32    = syscall.NewLazyDLL("gdi32.dll")

	procGetModuleHandle  = uiKernel32.NewProc("GetModuleHandleW")
	procRegisterClass    = uiUser32.NewProc("RegisterClassW")
	procCreateWindowEx   = uiUser32.NewProc("CreateWindowExW")
	procDefWindowProc    = uiUser32.NewProc("DefWindowProcW")
	procDestroyWindow    = uiUser32.NewProc("DestroyWindow")
	procPostQuitMessage  = uiUser32.NewProc("PostQuitMessage")
	procShowWindow       = uiUser32.NewProc("ShowWindow")
	procUpdateWindow     = uiUser32.NewProc("UpdateWindow")
	procGetMessage       = uiUser32.NewProc("GetMessageW")
	procTranslateMsg     = uiUser32.NewProc("TranslateMessage")
	procDispatchMsg      = uiUser32.NewProc("DispatchMessageW")
	procLoadCursor       = uiUser32.NewProc("LoadCursorW")
	procLoadIcon         = uiUser32.NewProc("LoadIconW")
	procSetWindowText    = uiUser32.NewProc("SetWindowTextW")
	procMessageBox       = uiUser32.NewProc("MessageBoxW")
	procSetForeground    = uiUser32.NewProc("SetForegroundWindow")
	procShellExecute     = uiShell32.NewProc("ShellExecuteW")
	procShellNotifyIcon  = uiShell32.NewProc("Shell_NotifyIconW")
	procSendMessage      = uiUser32.NewProc("SendMessageW")
	procInvalidateRect   = uiUser32.NewProc("InvalidateRect")
	procBeginPaint       = uiUser32.NewProc("BeginPaint")
	procEndPaint         = uiUser32.NewProc("EndPaint")
	procGetClientRect    = uiUser32.NewProc("GetClientRect")
	procFillRect         = uiUser32.NewProc("FillRect")
	procCreateFont       = uiGDI32.NewProc("CreateFontW")
	procCreateSolidBrush = uiGDI32.NewProc("CreateSolidBrush")
	procCreatePen        = uiGDI32.NewProc("CreatePen")
	procSelectObject     = uiGDI32.NewProc("SelectObject")
	procDeleteObject     = uiGDI32.NewProc("DeleteObject")
	procRoundRect        = uiGDI32.NewProc("RoundRect")
	procRectangle        = uiGDI32.NewProc("Rectangle")
	procSetBkMode        = uiGDI32.NewProc("SetBkMode")
	procSetTextColor     = uiGDI32.NewProc("SetTextColor")
	procDrawText         = uiUser32.NewProc("DrawTextW")
)

type point struct {
	X int32
	Y int32
}

type rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type paintStruct struct {
	Hdc         uintptr
	Erase       int32
	RcPaint     rect
	Restore     int32
	IncUpdate   int32
	RgbReserved [32]byte
}

type actionRegion struct {
	ID int
	R  rect
}

type wndClass struct {
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
}

type notifyIconData struct {
	Size             uint32
	HWnd             uintptr
	ID               uint32
	Flags            uint32
	CallbackMessage  uint32
	Icon             uintptr
	Tip              [128]uint16
	State            uint32
	StateMask        uint32
	Info             [256]uint16
	TimeoutOrVersion uint32
	InfoTitle        [64]uint16
	InfoFlags        uint32
	GuidItem         [16]byte
	BalloonIcon      uintptr
}

type uiRuntime struct {
	mu             sync.Mutex
	receiver       *receiverRuntime
	listener       net.Listener
	hwnd           uintptr
	icon           uintptr
	font           uintptr
	titleFont      uintptr
	smallFont      uintptr
	status         string
	ipRows         []string
	ipLoading      bool
	ipCount        int
	buttonFont     uintptr
	startupEnabled bool
}

var currentUI *uiRuntime

var actionRegions = []actionRegion{
	{ID: idCopyToken, R: rect{Left: 44, Top: 160, Right: 224, Bottom: 224}},
	{ID: idSelfTest, R: rect{Left: 44, Top: 240, Right: 224, Bottom: 304}},
	{ID: idFirewall, R: rect{Left: 646, Top: 226, Right: 796, Bottom: 276}},
	{ID: idStartup, R: rect{Left: 646, Top: 160, Right: 796, Bottom: 210}},
	{ID: idCopyAll, R: rect{Left: 646, Top: 292, Right: 796, Bottom: 342}},
	{ID: idExit, R: rect{Left: 740, Top: 30, Right: 820, Bottom: 66}},
	{ID: idHideToTray, R: rect{Left: 650, Top: 30, Right: 730, Bottom: 66}},
}

func runWindowsUI(host string, port int, token string, autoPaste, restoreClipboard, dryRun, discovery bool) error {
	stopLegacyHiddenReceiver()
	receiver, err := startReceiver(host, port, token, autoPaste, restoreClipboard, dryRun, discovery, false)
	if err != nil {
		return err
	}
	currentUI = &uiRuntime{
		receiver:  receiver,
		status:    "接收服务运行中",
		ipLoading: true,
	}
	currentUI.startupEnabled = isStartupEnabled()
	defer receiver.shutdown()

	if err := createMainWindow(); err != nil {
		return err
	}
	startReceiverServerAsync()
	messageLoop()
	return nil
}

func startReceiverServerAsync() {
	if currentUI == nil || currentUI.receiver == nil {
		return
	}
	go func() {
		time.Sleep(300 * time.Millisecond)
		listener, err := net.Listen("tcp", currentUI.receiver.Server.Addr)
		if err != nil {
			currentUI.setStatus("接收服务启动失败：" + err.Error())
			return
		}
		currentUI.listener = listener
		currentUI.setStatus("接收服务运行中")
		err = currentUI.receiver.Server.Serve(listener)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			currentUI.setStatus("接收服务异常：" + err.Error())
		}
	}()
}

func stopLegacyHiddenReceiver() {
	go func() {
		_ = exec.Command("taskkill", "/IM", "VoicePasteReceiverHidden.exe", "/F").Run()
	}()
}

type localIPInfo struct {
	IP    string
	Score int
}

func preferredIPv4s() []string {
	var infos []localIPInfo
	ifaces, err := net.Interfaces()
	if err != nil {
		return localIPv4s()
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			ip = ip.To4()
			if ip == nil {
				continue
			}
			infos = append(infos, localIPInfo{
				IP:    ip.String(),
				Score: networkScore(iface.Name, ip.String()),
			})
		}
	}
	sort.SliceStable(infos, func(i, j int) bool {
		if infos[i].Score != infos[j].Score {
			return infos[i].Score < infos[j].Score
		}
		return infos[i].IP < infos[j].IP
	})
	seen := map[string]bool{}
	var ips []string
	for _, info := range infos {
		if seen[info.IP] {
			continue
		}
		seen[info.IP] = true
		ips = append(ips, info.IP)
	}
	return ips
}

func networkScore(ifaceName, ip string) int {
	name := strings.ToLower(ifaceName)
	score := 10
	switch {
	case isPrivateIPv4(ip):
		score = 0
	case strings.HasPrefix(ip, "169.254."):
		score = 80
	}
	if strings.Contains(name, "wi-fi") || strings.Contains(name, "wifi") || strings.Contains(name, "ethernet") || strings.Contains(name, "以太网") || strings.Contains(name, "无线") {
		score -= 5
	}
	if strings.Contains(name, "virtual") || strings.Contains(name, "vmware") || strings.Contains(name, "hyper-v") || strings.Contains(name, "vethernet") || strings.Contains(name, "wsl") || strings.Contains(name, "docker") || strings.Contains(name, "vpn") || strings.Contains(name, "tailscale") || strings.Contains(name, "zerotier") {
		score += 50
	}
	return score
}

func isPrivateIPv4(value string) bool {
	ip := net.ParseIP(value).To4()
	if ip == nil {
		return false
	}
	return ip[0] == 10 || (ip[0] == 192 && ip[1] == 168) || (ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31)
}

func createMainWindow() error {
	instance, _, _ := procGetModuleHandle.Call(0)
	className := utf16("VoicePasteWindow")
	cursor, _, _ := procLoadCursor.Call(0, uintptr(idcArrow))
	icon, _, _ := procLoadIcon.Call(instance, 1)
	if icon == 0 {
		icon, _, _ = procLoadIcon.Call(0, uintptr(idiApp))
	}
	wc := wndClass{
		WndProc:    syscall.NewCallback(wndProc),
		Instance:   instance,
		Icon:       icon,
		Cursor:     cursor,
		Background: colorWindow + 1,
		ClassName:  className,
	}
	if ret, _, err := procRegisterClass.Call(uintptr(unsafe.Pointer(&wc))); ret == 0 {
		return fmt.Errorf("RegisterClass failed: %v", err)
	}

	hwnd, _, err := procCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16(appDisplayName))),
		wsOverlappedWindow,
		uintptr(cwUseDefault),
		uintptr(cwUseDefault),
		windowWidth,
		windowHeight,
		0,
		0,
		instance,
		0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowEx failed: %v", err)
	}
	currentUI.hwnd = hwnd
	currentUI.icon = icon
	currentUI.font = createUIFont(16, 400)
	currentUI.titleFont = createUIFont(28, 700)
	currentUI.smallFont = createUIFont(14, 400)
	currentUI.buttonFont = createUIFont(17, 600)
	createChildWindows(hwnd, instance)
	addTrayIcon(hwnd, icon)
	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)
	refreshIPsAsync()
	return nil
}

func createChildWindows(hwnd, instance uintptr) {
}

func wndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmPaint:
		paintMainWindow(hwnd)
		return 0
	case wmLButtonUp:
		handleClick(int16(lParam&0xffff), int16((lParam>>16)&0xffff))
		return 0
	case wmClose:
		hideWindow()
		return 0
	case wmSize:
		if int(wParam) == sizeMinimized {
			hideWindow()
			return 0
		}
	case wmTray:
		if lParam == wmLButtonDblClk || lParam == wmRButtonUp {
			showWindow()
			return 0
		}
	case wmCommand:
		handleCommand(int(wParam & 0xffff))
		return 0
	case wmDestroy:
		removeTrayIcon(hwnd)
		if currentUI != nil && currentUI.receiver != nil {
			currentUI.receiver.shutdown()
		}
		procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProc.Call(hwnd, uintptr(message), wParam, lParam)
	return ret
}

func handleCommand(id int) {
	if currentUI == nil || currentUI.receiver == nil {
		return
	}
	switch id {
	case idCopyToken:
		if err := writeClipboardText(currentUI.receiver.Token); err != nil {
			currentUI.setStatus("复制失败：" + err.Error())
			return
		}
		currentUI.setStatus("已复制 Token。")
	case idCopyAll:
		if err := writeClipboardText(currentUI.connectionInfo()); err != nil {
			currentUI.setStatus("复制失败：" + err.Error())
			return
		}
		currentUI.setStatus("已复制全部连接信息。")
	case idSelfTest:
		messageBox("点确定后，请在 3 秒内把光标放到记事本、微信、浏览器输入框等位置。", appDisplayName+" 自测")
		go func() {
			if err := runSelfTest(3*time.Second, appDisplayName+" self-test OK"); err != nil {
				currentUI.setStatus("自测失败：" + err.Error())
				return
			}
			currentUI.setStatus("自测粘贴已发送。")
		}()
	case idFirewall:
		if err := addFirewallRules(currentUI.receiver.Port); err != nil {
			currentUI.setStatus("防火墙规则启动失败：" + err.Error())
			return
		}
		currentUI.setStatus("已请求添加防火墙规则；如果弹出权限窗口，请允许。")
	case idStartup:
		if currentUI.startupEnabled {
			if err := removeStartupCommand(); err != nil {
				currentUI.setStatus("取消自启失败：" + err.Error())
				return
			}
			currentUI.startupEnabled = false
			currentUI.setStatus("已取消开机自启。")
		} else {
			if err := installStartupCommand(currentUI.receiver.Port, true); err != nil {
				currentUI.setStatus("开机自启设置失败：" + err.Error())
				return
			}
			currentUI.startupEnabled = true
			currentUI.setStatus("已设置开机自启。")
		}
	case idExit:
		procDestroyWindow.Call(currentUI.hwnd)
	case idHideToTray:
		hideWindow()
	}
}

func handleClick(x, y int16) {
	px, py := int32(x), int32(y)
	for _, region := range actionRegions {
		if px >= region.R.Left && px <= region.R.Right && py >= region.R.Top && py <= region.R.Bottom {
			handleCommand(region.ID)
			return
		}
	}
}

func addTrayIcon(hwnd, icon uintptr) {
	var data notifyIconData
	data.Size = uint32(unsafe.Sizeof(data))
	data.HWnd = hwnd
	data.ID = 1
	data.Flags = nifMessage | nifIcon | nifTip
	data.CallbackMessage = wmTray
	data.Icon = icon
	copy(data.Tip[:], syscall.StringToUTF16(appDisplayName+" 正在接收手机发送的文字"))
	procShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&data)))
}

func removeTrayIcon(hwnd uintptr) {
	var data notifyIconData
	data.Size = uint32(unsafe.Sizeof(data))
	data.HWnd = hwnd
	data.ID = 1
	procShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&data)))
}

func hideWindow() {
	if currentUI == nil || currentUI.hwnd == 0 {
		return
	}
	procShowWindow.Call(currentUI.hwnd, swHide)
	currentUI.setStatus("窗口已隐藏到系统托盘；点托盘图标可重新打开。")
}

func showWindow() {
	if currentUI == nil || currentUI.hwnd == 0 {
		return
	}
	procShowWindow.Call(currentUI.hwnd, swRestore)
	procSetForeground.Call(currentUI.hwnd)
}

func isStartupEnabled() bool {
	path, err := startupCommandPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

func refreshIPsAsync() {
	if currentUI == nil {
		return
	}
	go func() {
		ips := preferredIPv4s()
		rows := make([]string, 0, len(ips))
		for i, ip := range ips {
			label := "LAN"
			if i == 0 {
				label = "首选"
			}
			rows = append(rows, fmt.Sprintf("%s %d: %s", label, i+1, ip))
		}
		if len(rows) == 0 {
			rows = append(rows, "未检测到可用局域网 IP")
		}
		
		currentUI.mu.Lock()
		currentUI.ipRows = rows
		currentUI.ipCount = len(ips)
		currentUI.ipLoading = false
		currentUI.mu.Unlock()
		
		if currentUI.hwnd != 0 {
			procInvalidateRect.Call(currentUI.hwnd, 0, 1)
		}
	}()
}

func paintMainWindow(hwnd uintptr) {
	if currentUI == nil {
		return
	}
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	var client rect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
	fillRect(hdc, client, rgb(243, 244, 246))

	drawText(hdc, 30, 26, 400, 38, appDisplayName+" Windows 接收端 v2.0", currentUI.titleFont, rgb(17, 24, 39), dtLeft|dtVCenter|dtSingle)
	drawText(hdc, 32, 66, 560, 24, "手机语音输入，自动粘贴到当前 Windows 光标位置", currentUI.smallFont, rgb(107, 114, 128), dtLeft|dtVCenter|dtSingle)
	
	drawActionButton(hdc, actionRegions[6].R, "─ 隐藏", rgb(255, 255, 255), rgb(75, 85, 99), false)
	drawActionButton(hdc, actionRegions[5].R, "⏻ 退出", rgb(255, 255, 255), rgb(220, 38, 38), false)

	drawCard(hdc, 24, 100, 220, 290)
	drawCard(hdc, 260, 100, 350, 290)
	drawCard(hdc, 626, 100, 190, 290)
	
	drawStatusBar(hdc, client)

	drawText(hdc, 44, 118, 160, 28, "核心操作", currentUI.buttonFont, rgb(17, 24, 39), dtLeft|dtVCenter|dtSingle)
	drawActionButton(hdc, actionRegions[0].R, "🔑 复制 Token", rgb(59, 130, 246), rgb(255, 255, 255), true)
	drawActionButton(hdc, actionRegions[1].R, "📋 自测粘贴", rgb(16, 185, 129), rgb(255, 255, 255), true)
	drawText(hdc, 44, 330, 180, 22, "复制 Token 后，在安卓端测试。", currentUI.smallFont, rgb(107, 114, 128), dtLeft|dtVCenter|dtSingle)

	drawText(hdc, 280, 118, 160, 28, "网络状态", currentUI.buttonFont, rgb(17, 24, 39), dtLeft|dtVCenter|dtSingle)
	drawText(hdc, 282, 156, 180, 22, "IP 地址", currentUI.smallFont, rgb(107, 114, 128), dtLeft|dtVCenter|dtSingle)
	drawText(hdc, 550, 156, 40, 22, "端口", currentUI.smallFont, rgb(107, 114, 128), dtCenter|dtVCenter|dtSingle)
	drawLine(hdc, 280, 180, 590, 180, rgb(229, 231, 235))
	drawNetworkRows(hdc)

	drawText(hdc, 646, 118, 150, 28, "系统设置与高级", currentUI.buttonFont, rgb(17, 24, 39), dtLeft|dtVCenter|dtSingle)
	startupLabel := "☐ 开机自启"
	if currentUI.startupEnabled {
		startupLabel = "☑ 开机自启"
	}
	drawActionButton(hdc, actionRegions[3].R, startupLabel, rgb(249, 250, 251), rgb(17, 24, 39), false)
	drawActionButton(hdc, actionRegions[2].R, "⚙ 防火墙规则", rgb(249, 250, 251), rgb(17, 24, 39), false)
	drawActionButton(hdc, actionRegions[4].R, "⧉ 复制全部信息", rgb(249, 250, 251), rgb(17, 24, 39), false)
}

func drawNetworkRows(hdc uintptr) {
	currentUI.mu.Lock()
	rows := currentUI.ipRows
	isLoading := currentUI.ipLoading
	currentUI.mu.Unlock()

	if isLoading {
		rows = []string{"正在检测网络接口..."}
	}
	y := 194
	for i, row := range rows {
		if i >= 5 {
			drawText(hdc, 282, y, 300, 24, fmt.Sprintf("还有 %d 个地址，复制全部查看", len(rows)-i), currentUI.smallFont, rgb(59, 130, 246), dtLeft|dtVCenter|dtSingle)
			break
		}
		if i == 0 && !isLoading {
			fillRect(hdc, rect{Left: 276, Top: int32(y - 2), Right: 594, Bottom: int32(y + 26)}, rgb(239, 246, 255))
		}
		drawText(hdc, 282, y, 260, 24, row, currentUI.font, rgb(17, 24, 39), dtLeft|dtVCenter|dtSingle)
		drawText(hdc, 550, y, 40, 24, fmt.Sprintf("%d", currentUI.receiver.Port), currentUI.font, rgb(17, 24, 39), dtCenter|dtVCenter|dtSingle)
		y += 32
	}
}

func drawStatusBar(hdc uintptr, client rect) {
	fillRect(hdc, rect{Left: 0, Top: client.Bottom - 40, Right: client.Right, Bottom: client.Bottom}, rgb(255, 255, 255))
	drawLine(hdc, 0, client.Bottom - 40, client.Right, client.Bottom - 40, rgb(229, 231, 235))
	currentUI.mu.Lock()
	statusText := currentUI.status
	ipCount := currentUI.ipCount
	currentUI.mu.Unlock()
	status := fmt.Sprintf("✓ %s  |  监听 0.0.0.0:%d  |  当前可用 IP：%d", statusText, currentUI.receiver.Port, ipCount)
	drawText(hdc, 24, int(client.Bottom - 32), int(client.Right - 40), 24, status, currentUI.font, rgb(16, 185, 129), dtLeft|dtVCenter|dtSingle)
}

func drawCard(hdc uintptr, x, y, w, h int32) {
	drawRoundRect(hdc, rect{Left: x, Top: y, Right: x + w, Bottom: y + h}, rgb(255, 255, 255), rgb(229, 231, 235), 18)
}

func drawActionButton(hdc uintptr, r rect, label string, fill, textColor uintptr, primary bool) {
	border := rgb(209, 213, 219)
	if primary {
		border = fill
	}
	drawRoundRect(hdc, r, fill, border, 16)
	drawText(hdc, int(r.Left), int(r.Top), int(r.Right-r.Left), int(r.Bottom-r.Top), label, currentUI.buttonFont, textColor, dtCenter|dtVCenter|dtSingle)
}

func drawRoundRect(hdc uintptr, r rect, fill, border uintptr, radius uintptr) {
	brush, _, _ := procCreateSolidBrush.Call(fill)
	pen, _, _ := procCreatePen.Call(0, 1, border)
	oldBrush, _, _ := procSelectObject.Call(hdc, brush)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	procRoundRect.Call(hdc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom), radius, radius)
	procSelectObject.Call(hdc, oldBrush)
	procSelectObject.Call(hdc, oldPen)
	procDeleteObject.Call(brush)
	procDeleteObject.Call(pen)
}

func drawLine(hdc uintptr, x1, y1, x2, y2 int32, color uintptr) {
	fillRect(hdc, rect{Left: x1, Top: y1, Right: x2, Bottom: y2 + 1}, color)
}

func fillRect(hdc uintptr, r rect, color uintptr) {
	brush, _, _ := procCreateSolidBrush.Call(color)
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), brush)
	procDeleteObject.Call(brush)
}

func drawText(hdc uintptr, x, y, w, h int, text string, font uintptr, color uintptr, format uintptr) {
	r := rect{Left: int32(x), Top: int32(y), Right: int32(x + w), Bottom: int32(y + h)}
	oldFont, _, _ := procSelectObject.Call(hdc, font)
	procSetBkMode.Call(hdc, transparent)
	procSetTextColor.Call(hdc, color)
	ptr := utf16(text)
	procDrawText.Call(hdc, uintptr(unsafe.Pointer(ptr)), ^uintptr(0), uintptr(unsafe.Pointer(&r)), format)
	procSelectObject.Call(hdc, oldFont)
}

func dtRightFlags() uintptr {
	return dtLeft | dtVCenter | dtSingle
}

func rgb(r, g, b byte) uintptr {
	return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16
}

func (u *uiRuntime) connectionInfo() string {
	var b strings.Builder
	b.WriteString(appDisplayName + " Windows 接收端\r\n")
	b.WriteString(fmt.Sprintf("版本：%s\r\n", appVersion))
	for _, ip := range preferredIPv4s() {
		b.WriteString(fmt.Sprintf("Windows IP：%s\r\n", ip))
	}
	b.WriteString(fmt.Sprintf("端口：%d\r\n", u.receiver.Port))
	b.WriteString(fmt.Sprintf("Token：%s\r\n", u.receiver.Token))
	b.WriteString(fmt.Sprintf("局域网查找：%v\r\n", u.receiver.Discovery))
	b.WriteString("\r\n安卓 APP：点“查找”，或手动填写 Windows IP、端口、Token。")
	return b.String()
}

func (u *uiRuntime) ipListText() string {
	ips := preferredIPv4s()
	if len(ips) == 0 {
		return "未检测到可用局域网 IP"
	}
	return strings.Join(ips, "\r\n")
}

func (u *uiRuntime) setStatus(text string) {
	if u == nil {
		return
	}
	u.mu.Lock()
	u.status = strings.TrimPrefix(text, "状态：")
	u.mu.Unlock()
	if u.hwnd != 0 {
		procInvalidateRect.Call(u.hwnd, 0, 1)
	}
}

func addFirewallRules(port int) error {
	command := fmt.Sprintf(
		"New-NetFirewallRule -DisplayName 'VoicePaste Receiver TCP' -Direction Inbound -Action Allow -Protocol TCP -LocalPort %d -Profile Private -ErrorAction SilentlyContinue; New-NetFirewallRule -DisplayName 'VoicePaste Receiver UDP' -Direction Inbound -Action Allow -Protocol UDP -LocalPort %d -Profile Private -ErrorAction SilentlyContinue",
		port,
		port,
	)
	args := "-NoProfile -ExecutionPolicy Bypass -Command " + quotePowerShell(command)
	ret, _, err := procShellExecute.Call(
		currentUI.hwnd,
		uintptr(unsafe.Pointer(utf16("runas"))),
		uintptr(unsafe.Pointer(utf16("powershell.exe"))),
		uintptr(unsafe.Pointer(utf16(args))),
		0,
		0,
	)
	if ret <= 32 {
		return err
	}
	return nil
}

func quotePowerShell(text string) string {
	return "\"" + strings.ReplaceAll(text, "\"", "`\"") + "\""
}

func setWindowText(hwnd uintptr, text string) {
	procSetWindowText.Call(hwnd, uintptr(unsafe.Pointer(utf16(text))))
}

func createUIFont(height int32, weight int32) uintptr {
	fontName := utf16("Microsoft YaHei UI")
	font, _, _ := procCreateFont.Call(
		uintptr(height),
		0,
		0,
		0,
		uintptr(weight),
		0,
		0,
		0,
		1,
		0,
		0,
		5,
		0,
		uintptr(unsafe.Pointer(fontName)),
	)
	return font
}

func setControlFont(hwnd uintptr, font uintptr) {
	if hwnd == 0 || font == 0 {
		return
	}
	procSendMessage.Call(hwnd, wmSetFont, font, 1)
}

func messageBox(text, title string) {
	procMessageBox.Call(
		currentUI.hwnd,
		uintptr(unsafe.Pointer(utf16(text))),
		uintptr(unsafe.Pointer(utf16(title))),
		0,
	)
}

func messageLoop() {
	var m msg
	for {
		ret, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMsg.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMsg.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func utf16(text string) *uint16 {
	ptr, err := syscall.UTF16PtrFromString(text)
	if err != nil {
		return syscall.StringToUTF16Ptr("")
	}
	return ptr
}
