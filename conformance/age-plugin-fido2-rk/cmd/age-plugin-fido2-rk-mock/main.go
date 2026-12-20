/* SPDX-License-Identifier: CC0-1.0
 * SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
 */

package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/nixipi/nixipi-spec/conformance/age-plugin-fido2-rk/mock"
)

func main() {
	socket := flag.String("socket", "", "SOCK_SEQPACKET path the implementation connects to (AGE_FIDO2_RK_MOCK)")
	control := flag.String("control", "", "Unix stream socket for the harness's JSON-lines control requests")
	pin := flag.String("pin", "", "PIN to set; empty leaves the key without one")
	flag.Parse()
	if *socket == "" || *control == "" {
		fmt.Fprintln(os.Stderr, "usage: age-plugin-fido2-rk-mock -socket PATH -control PATH [-pin PIN]")
		os.Exit(2)
	}
	a := mock.New()
	if *pin != "" {
		a.PIN = []byte(*pin)
	}
	stop, err := a.Listen(*socket)
	if err != nil {
		fmt.Fprintln(os.Stderr, "age-plugin-fido2-rk-mock:", err)
		os.Exit(1)
	}
	defer stop()
	stopControl, err := a.ServeControl(*control)
	if err != nil {
		fmt.Fprintln(os.Stderr, "age-plugin-fido2-rk-mock:", err)
		os.Exit(1)
	}
	defer stopControl()
	fmt.Println("ready")
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	_ = os.Remove(*socket)
}
