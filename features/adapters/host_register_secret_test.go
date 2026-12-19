package adapters

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestRegistrationNeverExposesTokenSecret(t *testing.T) {
	ctx := context.Background()
	reg, err := NewFakeRegistry(RegistryOK, "")
	if err != nil {
		t.Fatal(err)
	}
	id, secret, err := reg.CreateToken(ctx)
	if err != nil || secret == "" {
		t.Fatalf("token: %v", err)
	}
	in := CoreHostInput{Name: "pve1", Address: "192.168.1.10", Port: CoreHostPort, TokenID: id, TokenSecret: secret}
	if err := reg.AddHost(ctx, in); err != nil {
		t.Fatal(err)
	}
	texts := []string{in.String(), in.GoString(), fmt.Sprintf("%v %+v %#v", in, in, in), strings.Join(reg.Calls(), " ")}
	for _, s := range texts {
		if strings.Contains(s, secret) {
			t.Errorf("geheim in tekst: %q", s)
		}
	}
	hosts, _ := reg.ListHosts(ctx)
	if len(hosts) != 1 || hosts[0].Port != 8006 || hosts[0].Status != HostStatusConnected {
		t.Errorf("registratieresultaat: %+v", hosts)
	}
}
