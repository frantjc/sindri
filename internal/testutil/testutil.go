// Package testutil runs Sindri for tests.
package testutil

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"dagger.io/dagger"
	"dagger.io/dagger/core"
	sindridev "github.com/frantjc/sindri/internal/dagger/clients/sindri-dev"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// session is the test binary's Dagger session, serving SindriDev from
// workspace. A session can serve a module only once, so the tests in a test
// binary share it.
type session struct {
	dag       *core.Query
	workspace *core.Workspace
	sindriDev *sindridev.SindriDev
}

var connect = sync.OnceValues(func() (*session, error) {
	// The session outlives any one test, so it isn't bound to one's context;
	// it ends when the test binary exits.
	ctx := context.Background()

	root, err := workspaceRoot()
	if err != nil {
		return nil, err
	}

	client, err := dagger.Connect(ctx)
	if err != nil {
		return nil, err
	}
	dag := core.NewQuery(client)

	// The workspace is made from the source on the host, which is the test's
	// container when it runs in Dagger, where the current workspace is that
	// of the module that runs the tests and not this one.
	workspace := dag.Host().
		Directory(root, core.HostDirectoryOpts{Gitignore: true, Exclude: []string{".git"}}).
		AsWorkspace()

	if err := workspace.ModuleSource("/.dagger").AsModule().Serve(ctx); err != nil {
		return nil, err
	}

	return &session{
		dag:       dag,
		workspace: workspace,
		// Not sindridev.Connect, which serves the module from the current
		// workspace.
		sindriDev: new(sindridev.SindriDev).WithGraphQLQuery(dag.QueryBuilder().Select("sindriDev")),
	}, nil
})

// hostname is the registry host in the references that tests pull, which
// an Instance's certificate is for. It is neither a loopback nor a private
// address, for which go-containerregistry would use plain HTTP unasked, so
// it only does so given name.Insecure.
const hostname = "test.sindri.frantj.cc"

// Port is the port that an Instance listens on.
const Port = 5000

// StartOpts configures Start.
type StartOpts struct {
	// Insecure serves plain HTTP instead of HTTPS.
	Insecure bool
}

// Apply implements StartOpt.
func (o *StartOpts) Apply(opts *StartOpts) {
	if o == nil {
		return
	}
	if o.Insecure {
		opts.Insecure = true
	}
}

// StartOpt configures Start.
type StartOpt interface {
	Apply(*StartOpts)
}

var WithInsecure = &StartOpts{Insecure: true}

// Instance is a running Sindri.
type Instance struct {
	// Dag is the test binary's Dagger session.
	Dag *core.Query
	// Service is the instance, which a container that binds it as hostname,
	// as Bind does, reaches at Registry.
	Service *core.Service
	// CACert is the PEM-encoded self-signed certificate that the instance
	// serves HTTPS with, or nil if it serves plain HTTP.
	CACert []byte

	addr string
	pool *x509.CertPool
}

// Registry is the registry that references pull from, hostname:Port.
func (i *Instance) Registry() string {
	return net.JoinHostPort(hostname, strconv.Itoa(Port))
}

// Bind returns the container with the instance bound as hostname, so that it
// reaches it at Registry.
func (i *Instance) Bind(ctr *core.Container) *core.Container {
	return ctr.WithServiceBinding(hostname, i.Service)
}

// Option returns an option that connects to the instance however the
// registry is addressed, as hostname doesn't resolve, and the instance's
// address differs in and outside of Dagger. If the instance serves HTTPS, it
// trusts its certificate, which TLS verifies against the requested host,
// hostname.
func (i *Instance) Option() remote.Option {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if i.pool != nil {
		transport.TLSClientConfig = &tls.Config{RootCAs: i.pool, MinVersion: tls.VersionTLS12}
	}
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, i.addr)
	}
	return remote.WithTransport(transport)
}

// Start runs Sindri as SindriDev.service does, building images with the
// module in modules/<module>, over HTTPS with a self-signed certificate for
// hostname unless StartOpts.Insecure, and storing them in a cache volume
// named after the test. Each call runs an instance of its own, which is
// stopped when the test finishes.
func Start(t testing.TB, module string, opts ...StartOpt) *Instance {
	t.Helper()
	ctx := t.Context()

	o := &StartOpts{}
	for _, opt := range opts {
		opt.Apply(o)
	}

	s, err := connect()
	require.NoError(t, err)

	var (
		i          = &Instance{Dag: s.dag}
		serviceOpt = sindridev.SindriDevServiceOpts{
			Module: module,
			// A cache volume of the test's own, so that it stores the images
			// that it pulls itself and not only finds those that another
			// test stored.
			Cache: "sindri-" + t.Name(),
		}
	)
	if !o.Insecure {
		crt, key, pool, err := selfSignedCert(hostname)
		require.NoError(t, err)

		i.CACert = crt
		i.pool = pool
		serviceOpt.TLSCrt = s.dag.File("tls.crt", string(crt))
		serviceOpt.TLSKey = s.dag.SetSecret("sindri-tls-key-"+uuid.NewString(), string(key))
	}

	i.Service, err = s.sindriDev.Service(s.workspace, serviceOpt).Start(ctx)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := i.Service.Stop(context.WithoutCancel(ctx))
		require.NoError(t, err)
	})

	i.addr, err = endpoint(ctx, s.dag, i.Service)
	require.NoError(t, err)

	return i
}

// Container returns the test binary's Dagger session and Sindri's image for
// the module in modules/<module>, as SindriDev.container builds it.
func Container(t testing.TB, module string) (*core.Query, *core.Container) {
	t.Helper()

	s, err := connect()
	require.NoError(t, err)

	return s.dag, s.sindriDev.Container(s.workspace, sindridev.SindriDevContainerOpts{Module: module})
}

// selfSignedCert returns a PEM-encoded self-signed certificate for the
// hostname, its PEM-encoded private key and a pool that trusts it.
func selfSignedCert(hostname string) ([]byte, []byte, *x509.CertPool, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, nil, err
	}

	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, nil, nil, err
	}

	now := time.Now()
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: hostname},
		DNSNames:              []string{hostname},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}, &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: hostname},
	}, &priv.PublicKey, priv)
	if err != nil {
		return nil, nil, nil, err
	}

	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, nil, nil, err
	}

	pool := x509.NewCertPool()
	pool.AddCert(cert)

	keyDER, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, nil, nil, err
	}

	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}),
		pool,
		nil
}

// workspaceRoot returns the nearest directory above the working directory,
// that of the test's package, with a dagger.toml.
func workspaceRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "dagger.toml")); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no dagger.toml above the working directory")
		}
		dir = parent
	}
}

// endpoint returns the host:port at which the Service's first endpoint can be
// reached, tunnelling it to the host when the Service's hostname doesn't
// resolve, i.e. outside of Dagger.
func endpoint(ctx context.Context, dag *core.Query, svc *core.Service) (string, error) {
	names, err := svc.Endpoints(ctx)
	if err != nil {
		return "", err
	}
	if len(names) == 0 {
		return "", errors.New("service has no endpoints")
	}
	name := names[0]

	hostname, err := svc.Hostname(ctx)
	if err != nil {
		return "", err
	}

	if _, err := net.DefaultResolver.LookupHost(ctx, hostname); err == nil {
		p, err := svc.EndpointByName(name).TCPPort(ctx)
		if err != nil {
			return "", err
		}

		return net.JoinHostPort(hostname, strconv.Itoa(p)), nil
	}

	// Tunnel the endpoint to a free port on the host.
	tunnel, err := dag.Host().Tunnel(
		svc.WithEndpoint(name, svc.EndpointByName(name).WithTCPPort(0)),
	).Start(ctx)
	if err != nil {
		return "", err
	}

	return tunnel.Address(ctx, name)
}

// WithProgress writes the progress of pulling an image to the test's output.
func WithProgress(t testing.TB) remote.Option {
	ctx := t.Context()
	updates := make(chan v1.Update)
	w := t.Output()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case update, ok := <-updates:
				if !ok {
					return
				}
				if update.Error != nil {
					_, _ = fmt.Fprintln(w, update.Error)
					continue
				}
				_, _ = fmt.Fprintf(w, "%d/%d\n", update.Complete, update.Total)
			}
		}
	}()
	return remote.WithProgress(updates)
}
