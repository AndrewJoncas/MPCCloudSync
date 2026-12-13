// mpccloudsyncd: the MPCCloudSync daemon. It keeps OneDrive folders in the MPC's browser (downloaded when used), keeps
// working folders backed up or cloud-backed, and draws the Cloud Sync tile's page in MENU (and the phone page).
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
	"time"

	"github.com/andrewjoncas/mpccloudsync/internal/app"
	"github.com/andrewjoncas/mpccloudsync/internal/fakegraph"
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
	webOn := flag.Bool("web", false, "serve the phone page whatever the setting says")
	restore := flag.Bool("restore", false, "bring every cloud-backed folder back to a plain folder, unmount, and exit (before an uninstall)")
	tileWait := flag.Duration("tile-wait", 90*time.Second, "turn the phone page on if no tile shows up within this time")
	showVersion := flag.Bool("version", false, "print the version")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	log.SetFlags(0)
	log.SetPrefix("mpccloudsync: ")

	opt := app.Options{Dir: *dir, ClientID: clientID, GoogleID: googleID, GoogleSecret: googleSecret, NSHelper: filepath.Join(exeDir, "mpccloudsync-nsmount")}
	if *demo {
		fg := fakegraph.New()
		fg.PendingPolls = 4
		fg.UserName, fg.UserEmail = "Demo User", "demo@outlook.com"
		base := fg.Start()
		demoContent(fg)
		opt.Authority, opt.Graph, opt.ClientID = base, base+"/v1.0", "demo"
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
	snap := a.Snapshot()
	ws := &web.Server{UI: u, Port: snap.WebPort}
	a.OnWebPage(func(on bool) {
		if err := ws.Set(on); err != nil {
			log.Printf("phone page: %v", err)
		}
	})
	if snap.WebPage || *webOn || *demo {
		if err := ws.Set(true); err != nil {
			log.Printf("phone page: %v", err)
		} else {
			log.Printf("phone page on port %d", snap.WebPort)
		}
	}

	stop := make(chan struct{})
	if err := os.MkdirAll(*pageDir, 0o755); err != nil {
		log.Printf("page folder: %v", err)
	}
	tileSeen := make(chan struct{}, 1)
	go listenTouches(*pageDir, u, tileSeen)
	go u.Run(*pageDir, stop)
	go func() {
		// No tile (a firmware the shim doesn't support yet): settings move to the phone page.
		select {
		case <-tileSeen:
		case <-time.After(*tileWait):
			if !tileInstalled(*pageDir) {
				log.Printf("no MENU tile on this firmware: the phone page stays on (port %d)", snap.WebPort)
				a.SetNoTile()
			}
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	<-sig
	log.Printf("stopping")
	close(stop)
	a.Stop()
}

// tileInstalled: the mode slot shim writes "slot" into the page folder when it has made our tile.
func tileInstalled(pageDir string) bool {
	_, err := os.Stat(filepath.Join(pageDir, "slot"))
	return err == nil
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
