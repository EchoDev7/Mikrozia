package routeros

import (
	"bufio"
	"context"
	"net"
	"testing"
)

func TestSyncContainerEnvUpdatesExistingXuiPort(t *testing.T) {
	var setSent []string
	client := Client{
		Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
			c1, c2 := net.Pipe()
			go func() {
				defer c2.Close()
				r := bufio.NewReader(c2)

				// 1. /login
				_, _ = readSentence(r)
				_ = writeSentence(c2, []string{"!done"})

				// 2. /container/print
				_, _ = readSentence(r)
				_ = writeSentence(c2, []string{
					"!re",
					"=.id=*1",
					"=name=mikrozia",
					"=tag=echodev7/mikrozia:v2.5.0-mikrozia",
					"=envlists=MIKROZIA_ENV",
					"=running=true",
					"=comment=[Mikrozia:container] Container",
				})
				_ = writeSentence(c2, []string{"!done"})

				// 3. /container/envs/print
				_, _ = readSentence(r)
				_ = writeSentence(c2, []string{
					"!re",
					"=.id=*A",
					"=list=MIKROZIA_ENV",
					"=key=XUI_PORT",
					"=value=2053",
				})
				_ = writeSentence(c2, []string{"!done"})

				// 4. /container/envs/set
				setSent, _ = readSentence(r)
				_ = writeSentence(c2, []string{"!done"})
			}()
			return c1, nil
		},
	}

	cfg := NATConnConfig{
		Host:     "172.16.10.1",
		Port:     8728,
		Username: "mikrozia-nat",
		Password: "secret",
	}

	res := client.SyncContainerEnv(context.Background(), cfg, "[Mikrozia:container] Container", "XUI_PORT", "48291")
	if res.State != "ok" || res.Action != "updated" || res.Envlist != "MIKROZIA_ENV" {
		t.Fatalf("unexpected SyncContainerEnv result: %+v", res)
	}
	if len(setSent) < 3 || setSent[0] != "/container/envs/set" || setSent[1] != "=.id=*A" || setSent[2] != "=value=48291" {
		t.Fatalf("unexpected set sentence: %v", setSent)
	}
}

func TestSyncContainerEnvAddsMissingXuiPort(t *testing.T) {
	var addSent []string
	client := Client{
		Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
			c1, c2 := net.Pipe()
			go func() {
				defer c2.Close()
				r := bufio.NewReader(c2)

				_, _ = readSentence(r)
				_ = writeSentence(c2, []string{"!done"})

				_, _ = readSentence(r)
				_ = writeSentence(c2, []string{
					"!re",
					"=.id=*1",
					"=name=mikrozia",
					"=tag=echodev7/mikrozia:v2.5.0-mikrozia",
					"=envlist=MIKROZIA_ENV",
					"=running=true",
				})
				_ = writeSentence(c2, []string{"!done"})

				_, _ = readSentence(r)
				_ = writeSentence(c2, []string{"!done"})

				addSent, _ = readSentence(r)
				_ = writeSentence(c2, []string{"!done"})
			}()
			return c1, nil
		},
	}

	cfg := NATConnConfig{
		Host:     "172.16.10.1",
		Port:     8728,
		Username: "mikrozia-nat",
		Password: "secret",
	}

	res := client.SyncContainerEnv(context.Background(), cfg, "", "XUI_PORT", "48291")
	if res.State != "ok" || res.Action != "added" || res.Envlist != "MIKROZIA_ENV" {
		t.Fatalf("unexpected SyncContainerEnv add result: %+v", res)
	}
	if len(addSent) < 4 || addSent[0] != "/container/envs/add" || addSent[1] != "=list=MIKROZIA_ENV" || addSent[2] != "=key=XUI_PORT" || addSent[3] != "=value=48291" {
		t.Fatalf("unexpected add sentence: %v", addSent)
	}
}
