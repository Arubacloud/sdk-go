// Command network-v2 builds the reference Network V2 topology (VPC, router,
// routed subnet, Internet Gateway, Security Group + rule, Network Interface,
// Elastic IP) and, with -cleanup, deletes it in reverse order.
//
// Credentials come from the environment, never from flags:
//
//	ARUBA_CLIENT_ID / ARUBA_CLIENT_SECRET  (client-credentials flow), or
//	ARUBA_TOKEN                            (pre-issued bearer token)
//
// Usage:
//
//	go run ./examples/network-v2 -projectID <id> [-baseURL https://...] [-cleanup] [-debug]
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Arubacloud/sdk-go/pkg/aruba"
)

func main() {
	projectID := flag.String("projectID", "", "Project ID (required)")
	baseURL := flag.String("baseURL", "", "API base URL (default: production)")
	tokenURL := flag.String("tokenURL", "", "Token issuer URL (default: production)")
	cleanup := flag.Bool("cleanup", false, "Delete the topology after creating it")
	debug := flag.Bool("debug", false, "Verbose HTTP logging")
	flag.Parse()
	if *projectID == "" {
		log.Fatal("-projectID is required")
	}

	opts := aruba.NewOptions()
	if tok := os.Getenv("ARUBA_TOKEN"); tok != "" {
		opts = opts.WithToken(tok)
	} else {
		opts = aruba.DefaultOptions(os.Getenv("ARUBA_CLIENT_ID"), os.Getenv("ARUBA_CLIENT_SECRET"))
	}
	if *baseURL != "" {
		opts = opts.WithBaseURL(*baseURL)
	} else {
		opts = opts.WithDefaultBaseURL()
	}
	if *tokenURL != "" {
		opts = opts.WithTokenIssuerURL(*tokenURL)
	}
	if *debug {
		opts = opts.WithNativeLogger()
	} else {
		opts = opts.WithNoLogs()
	}
	client, err := aruba.NewClient(opts)
	if err != nil {
		log.Fatalf("client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	n := client.FromNetworkV2()
	project := aruba.URI("/projects/" + *projectID)
	suffix := time.Now().Format("150405")
	wait := func(what string, w interface {
		WaitUntilReady(context.Context, ...aruba.WaitOption) error
		URI() string
	}, err error) {
		if err != nil {
			log.Fatalf("%s: %v", what, err)
		}
		if err := w.WaitUntilReady(ctx); err != nil {
			log.Fatalf("%s %s: %v", what, w.URI(), err)
		}
		fmt.Printf("%-18s %s\n", what, w.URI())
	}

	vpc, err := n.VPCs().Create(ctx, aruba.NewVPCV2().Named("sdk-v2-"+suffix).Tagged("sdk-example").
		InProject(project).WithCIDR("10.20.0.0/16").WithSubnetPrefixLength(24, 28, 24).
		BilledBy(aruba.BillingPeriodHour))
	wait("VPC", vpc, err)

	router, err := n.Routers().Create(ctx, aruba.NewRouterV2().OfEdition(aruba.RouterEditionBasic).
		Named("rtr-"+suffix).InVPC(vpc))
	wait("Router", router, err)

	subnet, err := n.Subnets().Create(ctx, aruba.NewSubnetV2().Named("frontend").InVPC(vpc).
		WithCIDR("10.20.10.0/24").WithGatewayIP("10.20.10.1").
		WithDHCPRange("10.20.10.20", "10.20.10.240").WithDNSServers("10.20.0.10").
		RoutedBy(router))
	wait("Subnet", subnet, err)

	igw, err := n.InternetGateways().Create(ctx, aruba.NewInternetGatewayV2().Named("igw-"+suffix).
		InRouter(router).OnPlatformNetwork().BilledBy(aruba.BillingPeriodHour))
	wait("InternetGateway", igw, err)

	sg, err := n.SecurityGroups().Create(ctx, aruba.NewSecurityGroupV2().Named("web-"+suffix).InProject(project))
	wait("SecurityGroup", sg, err)

	rule, err := n.SecurityRules().Create(ctx, aruba.NewSecurityRuleV2().Named("https-pubblico").
		InSecurityGroup(sg).WithDirection(aruba.RuleDirectionIngress).
		WithProtocol(aruba.RuleProtocolTCP).WithPort(443).TargetingCIDR("0.0.0.0/0"))
	wait("SecurityRule", rule, err)

	nic, err := n.NetworkInterfaces().Create(ctx, aruba.NewNetworkInterfaceV2().Named("web-01-eth0").
		InProject(project).OnSubnet(subnet).WithSecurityGroups(sg))
	wait("NetworkInterface", nic, err)

	eip, err := n.ElasticIPs().Create(ctx, aruba.NewElasticIPV2().Named("eip-"+suffix).
		InProject(project).ViaInternetGateway(igw).AssociatedWith(nic).BilledBy(aruba.BillingPeriodHour))
	wait("ElasticIP", eip, err)
	fmt.Printf("%-18s %s (%s)\n", "address", eip.Address(), eip.State())

	if !*cleanup {
		return
	}
	type deleter struct {
		ref interface {
			WaitUntilGone(context.Context, ...aruba.WaitOption) error
		}
		del  func() error
		what string
	}
	for _, d := range []deleter{
		{eip, func() error { return n.ElasticIPs().Delete(ctx, eip) }, "ElasticIP"},
		{nic, func() error { return n.NetworkInterfaces().Delete(ctx, nic) }, "NetworkInterface"},
		{rule, func() error { return n.SecurityRules().Delete(ctx, rule) }, "SecurityRule"},
		{sg, func() error { return n.SecurityGroups().Delete(ctx, sg) }, "SecurityGroup"},
		{igw, func() error { return n.InternetGateways().Delete(ctx, igw) }, "InternetGateway"},
		{subnet, func() error { return n.Subnets().Delete(ctx, subnet) }, "Subnet"},
		{router, func() error { return n.Routers().Delete(ctx, router) }, "Router"},
		{vpc, func() error { return n.VPCs().Delete(ctx, vpc) }, "VPC"},
	} {
		if err := d.del(); err != nil {
			log.Fatalf("delete %s: %v", d.what, err)
		}
		if err := d.ref.WaitUntilGone(ctx); err != nil {
			log.Fatalf("wait delete %s: %v", d.what, err)
		}
		fmt.Printf("deleted %s\n", d.what)
	}
}
