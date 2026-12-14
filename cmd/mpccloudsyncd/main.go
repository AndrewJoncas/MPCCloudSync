// mpccloudsyncd: the MPCCloudSync daemon. It keeps OneDrive folders in the MPC's browser (downloaded when used), keeps
// working folders backed up or cloud-backed, and draws the Cloud Sync tile's page in MENU.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/andrewjoncas/mpccloudsync/internal/app"
	"github.com/andrewjoncas/mpccloudsync/internal/fakegraph"
	"github.com/andrewjoncas/mpccloudsync/internal/firmware"
	"github.com/andrewjoncas/mpccloudsync/internal/ui"
	"github.com/andrewjoncas/mpccloudsync/internal/web"
)

// Set at build time (-ldflags "-X main.version=... -X main.clientID=... -X main.googleID=... -X main.googleSecret=...").
var (
	version      = "dev"
	clientID     = ""
	googleID     = ""
	googleSecret = "" // Google issues one to "TVs and Limited Input devices" clients; it isn't confidential on a device
)

func main() {
	exe, _ := os.Executable()
	exeDir := filepath.Dir(exe)
	dir := flag.String("dir", exeDir, "the addin's folder: config.json, accounts/")
	pageDir := flag.String("page-dir", "/run/openmpc-page/slots/mpccloudsync", "the MENU tile's page folder (frame.png, input.sock)")
	demo := flag.Bool("demo", false, "run against a built-in fake OneDrive (try the UI without an account)")
	restore := flag.Bool("restore", false, "bring every cloud-backed folder back to a plain folder, unmount, and exit (before an uninstall)")
	checkFW := flag.Bool("check-firmware", false, "say whether this MPC's firmware has the Cloud Sync tile (exit 0) or not (exit 3)")
	showVersion := flag.Bool("version", false, "print the version")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	log.SetFlags(0)
	log.SetPrefix("mpccloudsync: ")
	if *checkFW {
		ok, label, err := firmware.Check()
		switch {
		case err != nil:
			fmt.Fprintln(os.Stderr, "can't check the firmware:", err)
			os.Exit(3)
		case !ok:
			fmt.Fprintf(os.Stderr, "%s; this one is an %s.\n", firmware.Need, label)
			os.Exit(3)
		}
		fmt.Println("supported:", label)
		return
	}
	if !*demo && !*restore {
		// Only firmware with the Cloud Sync tile in MENU: anywhere else there'd be no way in, so do nothing.
		if ok, label, err := firmware.Check(); err != nil || !ok {
			if err == nil {
				err = fmt.Errorf("%s", label)
			}
			log.Printf("not starting: %s (%v)", firmware.Need, err)
			return
		}
	}

	opt := app.Options{Dir: *dir, ClientID: clientID, GoogleID: googleID, GoogleSecret: googleSecret, Version: version, NSHelper: filepath.Join(exeDir, "mpccloudsync-nsmount")}
	if *demo {
		fg := fakegraph.New()
		fg.PendingPolls = 4
		fg.UserName, fg.UserEmail = "Demo User", "demo@outlook.com"
		base := fg.Start()
		demoContent(fg)
		opt.Authority, opt.Graph, opt.ClientID = base, base+"/v1.0", "demo"
		opt.Version = "" // no update check in the demo
		log.Printf("demo mode: fake OneDrive at %s", base)
	}
	a, err := app.New(opt)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if *restore {
		if err := a.Start(ctx); err != nil {
			log.Fatal(err)
		}
		if err := a.RestoreAll(); err != nil {
			log.Fatalf("restore: %v", err)
		}
		log.Printf("every cloud-backed folder is a plain folder again")
		return
	}

	if err := a.Start(ctx); err != nil {
		log.Fatal(err)
	}
	u := ui.New(a, version)
	if *demo { // try the screens in a browser on the computer running the demo
		ws := &web.Server{UI: u, Port: 8791}
		if err := ws.Set(true); err != nil {
			log.Printf("demo page: %v", err)
		} else {
			log.Printf("demo: open http://localhost:8791")
		}
	}

	stop := make(chan struct{})
	if err := os.MkdirAll(*pageDir, 0o755); err != nil {
		log.Printf("page folder: %v", err)
	}
	tileSeen := make(chan struct{}, 1)
	go listenTouches(*pageDir, u, tileSeen)
	go u.Run(*pageDir, stop)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	<-sig
	log.Printf("stopping")
	close(stop)
	a.Stop()
}

// listenTouches reads the page host's datagrams: "enter", "leave", "size W H", "down X Y", "drag X Y", "up X Y".
func listenTouches(pageDir string, u *ui.UI, seen chan<- struct{}) {
	sock := filepath.Join(pageDir, "input.sock")
	os.Remove(sock)
	conn, err := net.ListenUnixgram("unixgram", &net.UnixAddr{Name: sock, Net: "unixgram"})
	if err != nil {
		log.Printf("touch socket: %v", err)
		return
	}
	os.Chmod(sock, 0o666)
	buf := make([]byte, 256)
	once := false
	for {
		n, err := conn.Read(buf)
		if err != nil {
			log.Printf("touch socket: %v", err)
			return
		}
		f := strings.Fields(string(buf[:n]))
		if len(f) == 0 {
			continue
		}
		if !once {
			once = true
			select {
			case seen <- struct{}{}:
			default:
			}
		}
		x, y := 0, 0
		if len(f) >= 3 {
			x, _ = strconv.Atoi(f[1])
			y, _ = strconv.Atoi(f[2])
		}
		u.Touch(f[0], x, y)
	}
}

func demoContent(fg *fakegraph.Server) {
	wav := func(n int) []byte { return make([]byte, n) }
	for _, p := range []string{"Kick Deep.wav", "Kick Punch.wav", "Snare Crack.wav", "Hat Closed.wav", "Hat Open.wav", "Clap Wide.wav"} {
		fg.Put("/Samples/Drums/"+p, wav(48000+len(p)*1000))
	}
	for _, p := range []string{"Amen 170.wav", "Think Break.wav", "Pad Wash Cm.wav"} {
		fg.Put("/Samples/Loops/"+p, wav(900000))
	}
	fg.Put("/Samples/Vocals/Hook Take 3.wav", wav(1500000))
	fg.Put("/Kits/Dusty Kit.xpm", []byte("kit"))
	fg.Put("/Kits/Lo-Fi Keys.xpm", []byte("kit"))
	fg.Put("/Documents/Notes.txt", []byte("notes"))
	fg.Mkdir("/Pictures")
}
