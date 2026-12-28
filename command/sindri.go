package command

import (
	"context"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"time"

	"dagger.io/dagger"
	"dagger.io/dagger/core"
	"github.com/adrg/xdg"
	"github.com/frantjc/sindri"
	"github.com/frantjc/sindri/backend"
	"github.com/frantjc/sindri/internal/logutil"
	"github.com/spf13/cobra"
	"golang.org/x/sync/errgroup"
)

var (
	cache = path.Join(xdg.CacheHome, "sindri")
)

func NewSindri(version string) *cobra.Command {
	var (
		address    string
		module     string
		storage    string
		certFile   string
		keyFile    string
		slogConfig = new(logutil.SlogConfig)
		cmd        = &cobra.Command{
			Use:           "sindri",
			Version:       version,
			SilenceErrors: true,
			SilenceUsage:  true,
			PersistentPreRun: func(cmd *cobra.Command, _ []string) {
				handler := slog.NewTextHandler(cmd.OutOrStdout(), &slog.HandlerOptions{
					Level: slogConfig,
				})
				cmd.SetContext(logutil.SloggerInto(cmd.Context(), slog.New(handler)))
			},
			RunE: func(cmd *cobra.Command, _ []string) error {
				var (
					eg, ctx = errgroup.WithContext(cmd.Context())
					srv     = &http.Server{
						ReadHeaderTimeout: time.Second * 5,
						BaseContext: func(_ net.Listener) context.Context {
							return cmd.Context()
						},
						ErrorLog: log.New(io.Discard, "", 0),
					}
					log = logutil.SloggerFrom(ctx)
				)

				lis, err := net.Listen("tcp", address)
				if err != nil {
					return err
				}
				defer lis.Close()

				if os.MkdirAll(filepath.Join(xdg.StateHome, "sindri"), 0755); err != nil {
					return err
				}

				daggerLog, err := os.Create(filepath.Join(xdg.StateHome, "sindri/dagger.log"))
				if err != nil {
					return err
				}
				defer daggerLog.Close()

				client, err := dagger.Connect(ctx,
					dagger.WithLogOutput(daggerLog),
					dagger.WithVerbosity(int(slogConfig.Level()/4)),
				)
				if err != nil {
					return err
				}
				defer client.Close()

				dag := core.NewQuery(client)

				log.Info("serving module...", "module", module)

				if err = dag.ModuleSource(module).AsModule().Serve(ctx); err != nil {
					return fmt.Errorf("serve module %s: %w", module, err)
				}

				if !cmd.Flag("backend").Changed {
					if os.MkdirAll(cache, 0755); err != nil {
						return err
					}
				}

				b, err := backend.OpenBackend(ctx, storage)
				if err != nil {
					return err
				}
				defer b.Close()

				srv.Handler = sindri.Handler(dag, b)

				eg.Go(func() error {
					<-ctx.Done()
					if err = srv.Shutdown(context.WithoutCancel(ctx)); err != nil {
						return err
					}
					return ctx.Err()
				})

				eg.Go(func() error {
					log.Info("listening...", "addr", lis.Addr().String())

					if certFile != "" {
						return srv.ServeTLS(lis, certFile, keyFile)
					}

					return srv.Serve(lis)
				})

				return eg.Wait()
			},
		}
	)

	cmd.Flags().BoolP("help", "h", false, "Help for "+cmd.Name())
	cmd.Flags().Bool("version", false, "Version for "+cmd.Name())
	cmd.SetVersionTemplate("{{ .Version }}")

	slogConfig.AddFlags(cmd.Flags())

	cmd.Flags().StringVar(&address, "addr", ":5000", "Address to listen on")
	cmd.Flags().StringVar(&module, "module", ".", "Sindri module to build images with, a local path or Git reference")
	// no_tmp_dir writes blobs next to where they go rather than in os.TempDir,
	// from which they couldn't be renamed onto a volume mounted at cache.
	cmd.Flags().StringVar(&storage, "backend", fmt.Sprintf("file://%s?no_tmp_dir=1", cache), "Storage backend URL")

	cmd.Flags().StringVar(&certFile, "tls-crt", "", "TLS certificate file")
	_ = cmd.MarkFlagFilename("tls-crt", "crt", "pem", "cer")
	cmd.Flags().StringVar(&keyFile, "tls-key", "", "TLS private key file")
	_ = cmd.MarkFlagFilename("tls-key", "key", "pem")
	cmd.MarkFlagsRequiredTogether("tls-crt", "tls-key")

	return cmd
}
