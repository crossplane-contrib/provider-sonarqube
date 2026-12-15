/*
Copyright 2026 The Crossplane Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package main runs the SonarQube provider controller.
package main

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/KimMachineGun/automemlimit/memlimit"
	"github.com/alecthomas/kingpin/v2"
	"github.com/pkg/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/leaderelection/resourcelock"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/metrics"

	changelogsv1alpha1 "github.com/crossplane/crossplane-runtime/v2/apis/changelogs/proto/v1alpha1"
	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/feature"
	"github.com/crossplane/crossplane-runtime/v2/pkg/gate"
	"github.com/crossplane/crossplane-runtime/v2/pkg/logging"
	"github.com/crossplane/crossplane-runtime/v2/pkg/ratelimiter"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/customresourcesgate"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/statemetrics"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/crossplane/provider-sonarqube/apis"
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	observecache "github.com/crossplane/provider-sonarqube/internal/clients/common/cache"
	sonarqube "github.com/crossplane/provider-sonarqube/internal/controller"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
	"github.com/crossplane/provider-sonarqube/internal/version"
)

// main runs the SonarQube provider controller.
//
//nolint:funlen,mnd,nlreturn,varnamelen // Default crossplane template main function, which is expected to be long and have many variables
func main() {
	var (
		app            = kingpin.New(filepath.Base(os.Args[0]), "SonarQube support for Crossplane.").DefaultEnvars()
		debug          = app.Flag("debug", "Run with debug logging.").Short('d').Bool()
		leaderElection = app.Flag("leader-election", "Use leader election for the controller manager.").Short('l').Default("false").Envar("LEADER_ELECTION").Bool()

		syncInterval            = app.Flag("sync", "How often all resources will be double-checked for drift from the desired state.").Short('s').Default("1h").Duration()
		pollInterval            = app.Flag("poll", "How often individual resources will be checked for drift from the desired state").Default("1m").Duration()
		minPollInterval         = app.Flag("min-poll-interval", "Shortest poll interval a resource may request with the crossplane.io/poll-interval annotation. Shorter requests are raised to this value. Must not be negative, 0 removes the limit.").Default("30s").Duration()
		pollJitterPercentage    = app.Flag("poll-jitter-percentage", "Spread each poll by up to this percentage of its interval, in both directions but never below --min-poll-interval. 0 disables it, and it cannot exceed "+strconv.Itoa(helpers.MaxPollJitterPercentage)+".").Default("10").Int()
		creationGracePeriod     = app.Flag("creation-grace-period", "How long after creating a resource a report that it does not exist is not trusted, for external APIs that are eventually consistent. Deleting a resource within this period also waits for it to end. Must not be negative, 0 disables it.").Default(helpers.DefaultCreationGracePeriod.String()).Duration()
		pollStateMetricInterval = app.Flag("poll-state-metric", "State metric recording interval").Default("5s").Duration()

		maxReconcileRate = app.Flag("max-reconcile-rate", "The global maximum rate per second at which resources may checked for drift from the desired state.").Default("10").Int()

		enableSecretCache = app.Flag("enable-secret-cache", "Enable caching of Kubernetes Secrets. Disable to read Secrets directly from the API server.").Default("true").Envar("ENABLE_SECRET_CACHE").Bool()

		enableManagementPolicies = app.Flag("enable-management-policies", "Enable support for Management Policies.").Default("true").Envar("ENABLE_MANAGEMENT_POLICIES").Bool()
		enableChangeLogs         = app.Flag("enable-changelogs", "Enable support for capturing change logs during reconciliation.").Default("false").Envar("ENABLE_CHANGE_LOGS").Bool()
		changelogsSocketPath     = app.Flag("changelogs-socket-path", "Path for changelogs socket (if enabled)").Default("/var/run/changelogs/changelogs.sock").Envar("CHANGELOGS_SOCKET_PATH").String()

		responseHeaderTimeout = app.Flag("sonarqube-response-header-timeout", "How long to wait for SonarQube's response headers once a request is written. Must not be negative, 0 disables the timeout.").Default(common.DefaultResponseHeaderTimeout.String()).Envar("SONARQUBE_RESPONSE_HEADER_TIMEOUT").Duration()

		enableObserveCache     = app.Flag("enable-observe-cache", "Enable the alpha cache of SonarQube list responses read during Observe.").Default("false").Envar("ENABLE_OBSERVE_CACHE").Bool()
		observeCacheTTL        = app.Flag("observe-cache-ttl", "Lifetime of an observe cache entry. Must be greater than 0 and lower than --creation-grace-period.").Default(observecache.DefaultTTL.String()).Envar("OBSERVE_CACHE_TTL").Duration()
		observeCacheMaxEntries = app.Flag("observe-cache-max-entries", "Maximum number of observe cache entries. Must be greater than 0.").Default(strconv.Itoa(observecache.DefaultMaxEntries)).Envar("OBSERVE_CACHE_MAX_ENTRIES").Int()
	)
	kingpin.MustParse(app.Parse(os.Args[1:]))

	zl := zap.New(zap.UseDevMode(*debug))

	log := logging.NewLogrLogger(zl.WithName("provider-sonarqube"))
	if *debug {
		// The controller-runtime is *very* verbose even at info level, so we only
		// provide it a real logger when we're running in debug mode.
		ctrl.SetLogger(zl)
	} else {
		// Setting the controller-runtime logger to a no-op logger by default. This
		// is not really needed, but otherwise we get a warning from the
		// controller-runtime.
		ctrl.SetLogger(zap.New(zap.WriteTo(io.Discard)))
	}

	kingpin.FatalIfError(common.ConfigureHTTPClients(*responseHeaderTimeout), "Invalid SonarQube response header timeout")
	kingpin.FatalIfError(helpers.ValidateMinPollInterval(*minPollInterval), "Invalid minimum poll interval")

	kingpin.FatalIfError(helpers.ValidatePollJitterPercentage(*pollJitterPercentage), "Invalid poll jitter percentage")

	kingpin.FatalIfError(helpers.ValidateCreationGracePeriod(*creationGracePeriod), "Invalid creation grace period")

	if *enableObserveCache {
		// The cache retains SonarQube responses on top of the provider's own
		// needs: let the GC know about the container memory limit. This is a
		// no-op when GOMEMLIMIT is set explicitly.
		memLimit, err := memlimit.Set()
		if err != nil {
			log.Info("Cannot set GOMEMLIMIT from the container memory limit", "error", err)
		}

		kingpin.FatalIfError(observecache.Configure(observecache.Options{
			Enabled:             true,
			TTL:                 *observeCacheTTL,
			CreationGracePeriod: *creationGracePeriod,
			MaxEntries:          *observeCacheMaxEntries,
		}), "Invalid observe cache configuration")
		log.Info("Alpha feature enabled", "flag", "observe-cache", "ttl", *observeCacheTTL, "maxEntries", *observeCacheMaxEntries, "goMemLimit", memLimit)
	}

	cfg, err := ctrl.GetConfig()
	kingpin.FatalIfError(err, "Cannot get API server rest config")

	scheme, err := newScheme()
	kingpin.FatalIfError(err, "Cannot build the manager scheme")

	mgr, err := ctrl.NewManager(ratelimiter.LimitRESTConfig(cfg, *maxReconcileRate), ctrl.Options{
		Scheme: scheme,
		Client: clientOptions(*enableSecretCache),
		Cache:  cacheOptions(syncInterval),

		// controller-runtime uses both ConfigMaps and Leases for leader
		// election by default. Leases expire after 15 seconds, with a
		// 10 seconds renewal deadline. We've observed leader loss due to
		// renewal deadlines being exceeded when under high load - i.e.
		// hundreds of reconciles per second and ~200rps to the API
		// server. Switching to Leases only and longer leases appears to
		// alleviate this.
		LeaderElection:             *leaderElection,
		LeaderElectionID:           "crossplane-leader-election-provider-sonarqube",
		LeaderElectionResourceLock: resourcelock.LeasesResourceLock,
		LeaseDuration: func() *time.Duration {
			d := 60 * time.Second
			return &d
		}(),
		RenewDeadline: func() *time.Duration {
			d := 50 * time.Second
			return &d
		}(),
	})
	kingpin.FatalIfError(err, "Cannot create controller manager")

	metricRecorder := managed.NewMRMetricRecorder()
	stateMetrics := statemetrics.NewMRStateMetrics()

	metrics.Registry.MustRegister(metricRecorder)
	metrics.Registry.MustRegister(stateMetrics)

	o := controller.Options{
		Logger:                  log,
		MaxConcurrentReconciles: *maxReconcileRate,
		PollInterval:            *pollInterval,
		GlobalRateLimiter:       ratelimiter.NewGlobal(*maxReconcileRate),
		Features:                &feature.Flags{},
		Gate:                    new(gate.Gate[schema.GroupVersionKind]),
		MetricOptions: &controller.MetricOptions{
			PollStateMetricInterval: *pollStateMetricInterval,
			MRMetrics:               metricRecorder,
			MRStateMetrics:          stateMetrics,
		},
	}

	if *enableManagementPolicies {
		o.Features.Enable(feature.EnableBetaManagementPolicies)
		log.Info("Beta feature enabled", "flag", feature.EnableBetaManagementPolicies)
	}

	if *enableChangeLogs {
		o.Features.Enable(feature.EnableAlphaChangeLogs)
		log.Info("Alpha feature enabled", "flag", feature.EnableAlphaChangeLogs)

		conn, err := grpc.NewClient("unix://"+*changelogsSocketPath, grpc.WithTransportCredentials(insecure.NewCredentials()))
		kingpin.FatalIfError(err, "failed to create change logs client connection at %s", *changelogsSocketPath)

		clo := controller.ChangeLogOptions{
			ChangeLogger: managed.NewGRPCChangeLogger(
				changelogsv1alpha1.NewChangeLogServiceClient(conn),
				managed.WithProviderVersion("provider-sonarqube:"+version.Version)),
		}
		o.ChangeLogOptions = &clo
	}

	kingpin.FatalIfError(customresourcesgate.Setup(mgr, o), "Cannot setup CRD gate controller")
	kingpin.FatalIfError(sonarqube.SetupGated(mgr, helpers.Options{
		Options:              o,
		MinPollInterval:      *minPollInterval,
		PollJitterPercentage: *pollJitterPercentage,
		CreationGracePeriod:  *creationGracePeriod,
	}), "Cannot setup SonarQube controllers")
	kingpin.FatalIfError(mgr.Start(ctrl.SetupSignalHandler()), "Cannot start controller manager")
}

// newScheme returns the manager scheme. It must be complete before the manager
// is built: cacheOptions refers to CustomResourceDefinitions, and
// ctrl.NewManager resolves the types of cache.Options.ByObject against it.
func newScheme() (*runtime.Scheme, error) {
	scheme := runtime.NewScheme()
	builder := runtime.NewSchemeBuilder(clientgoscheme.AddToScheme, apis.AddToScheme, apiextensionsv1.AddToScheme)

	err := builder.AddToScheme(scheme)
	if err != nil {
		return nil, errors.Wrap(err, "cannot add types to scheme")
	}

	return scheme, nil
}

// cacheOptions returns the manager cache options.
//
// SyncPeriod in ctrl.Options has been removed since controller-runtime v0.16.0;
// the recommended way is to set it in cache.Options instead.
//
// The safe-start CRD gate watches every CustomResourceDefinition in the
// cluster, not only the ones of this provider, and only reads their group,
// kind, versions and status, so their schemas are stripped before they enter
// the informer cache. CRDs read through the cache are therefore incomplete and
// must never be written back to the API server.
func cacheOptions(syncInterval *time.Duration) cache.Options {
	return cache.Options{
		SyncPeriod: syncInterval,
		ByObject: map[client.Object]cache.ByObject{
			&apiextensionsv1.CustomResourceDefinition{}: {
				Transform: customresourcesgate.TransformStripCRDSchema,
			},
		},
	}
}

// clientOptions returns the manager client options, which also apply to the
// native connection publishers. Kinds listed in DisableFor are read directly
// from the API server instead of the cache.
func clientOptions(enableSecretCache bool) client.Options {
	opts := client.Options{Cache: &client.CacheOptions{}}

	if !enableSecretCache {
		opts.Cache.DisableFor = append(opts.Cache.DisableFor, &corev1.Secret{})
	}

	return opts
}
