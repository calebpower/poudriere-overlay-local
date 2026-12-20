PORTNAME=	oc
PORTVERSION=	2026.12.15
CATEGORIES=	www

MAINTAINER=	cpower@axonibyte.com
COMMENT=	Command-line client for OtterIO object storage, fork of MinIO's mc
WWW=		https://github.com/soulteary/oc

LICENSE=	APACHE20
LICENSE_FILE=	${WRKSRC}/LICENSE

USES=		go:modules

# The repository is soulteary/oc but go.mod still names the module github.com/soulteary/mc
# (an older fork of the same lineage lives at that path), so the module proxy cannot serve
# this tree under its own name. Fetched from GitHub by tag; the dependency tuple below was
# generated with `make gomod-vendor` against this tag and is what pins the build.
USE_GITHUB=	yes
GH_ACCOUNT=	soulteary
GH_PROJECT=	oc
GH_TAGNAME=	RELEASE.2026-12-15T19-14-39Z

GO_TARGET=	.:${PORTNAME}

# Same five version constants as www/minio-client, which this is a fork of
# (cmd/build-constants.go); without them the binary reports DEVELOPMENT.GOGET.
GO_BUILDFLAGS=	-ldflags=' \
		-X github.com/soulteary/mc/cmd.Version=${PORTVERSION} \
		-X github.com/soulteary/mc/cmd.ReleaseTag=${GH_TAGNAME} \
		-X github.com/soulteary/mc/cmd.CommitID=${COMMIT_ID} \
		-X github.com/soulteary/mc/cmd.ShortCommitID=${COMMIT_ID:C|(............).*|\1|} \
		-X github.com/soulteary/mc/cmd.GOPATH=${WRKSRC} ${STRIP} -w'
COMMIT_ID=	b57d253f54ea3cba122105b35693338ef842cd63

PLIST_FILES=	bin/${PORTNAME}

GH_TUPLE=	\
		beorn7:perks:v1.0.1:beorn7_perks/vendor/github.com/beorn7/perks \
		cespare:xxhash:v2.3.0:cespare_xxhash_v2/vendor/github.com/cespare/xxhash/v2 \
		cheggaaa:pb:v1.0.30:cheggaaa_pb/vendor/github.com/cheggaaa/pb \
		clipperhouse:uax29:v2.7.0:clipperhouse_uax29_v2/vendor/github.com/clipperhouse/uax29/v2 \
		coreos:go-semver:v0.3.1:coreos_go_semver/vendor/github.com/coreos/go-semver \
		coreos:go-systemd:v22.7.0:coreos_go_systemd_v22/vendor/github.com/coreos/go-systemd/v22 \
		dgrijalva:jwt-go:v3.2.0:dgrijalva_jwt_go/vendor/github.com/dgrijalva/jwt-go \
		dswarbrick:smart:6fe037e2b05f:dswarbrick_smart/vendor/github.com/dswarbrick/smart \
		dustin:go-humanize:v1.1.0:dustin_go_humanize/vendor/github.com/dustin/go-humanize \
		etcd-io:etcd:v3.7.4:etcd_io_etcd \
		fatih:color:v1.19.0:fatih_color/vendor/github.com/fatih/color \
		fatih:structs:v1.1.0:fatih_structs/vendor/github.com/fatih/structs \
		felixge:fgprof:v0.9.5:felixge_fgprof/vendor/github.com/felixge/fgprof \
		go-check:check:10cb98267c6c:go_check_check/vendor/gopkg.in/check.v1 \
		go-ini:ini:v1.68.0:go_ini_ini/vendor/gopkg.in/ini.v1 \
		go-ole:go-ole:v1.3.0:go_ole_go_ole/vendor/github.com/go-ole/go-ole \
		go-yaml:yaml:v2.4.0:go_yaml_yaml/vendor/gopkg.in/yaml.v2 \
		go-yaml:yaml:v3.0.1:go_yaml_yaml_1/vendor/gopkg.in/yaml.v3 \
		golang:crypto:v0.60.0:golang_crypto/vendor/golang.org/x/crypto \
		golang:net:v0.64.0:golang_net/vendor/golang.org/x/net \
		golang:protobuf:v1.5.4:golang_protobuf/vendor/github.com/golang/protobuf \
		golang:sys:v0.50.0:golang_sys/vendor/golang.org/x/sys \
		golang:term:v0.48.0:golang_term/vendor/golang.org/x/term \
		golang:text:v0.44.0:golang_text/vendor/golang.org/x/text \
		google:go-genproto:1e707ab9fbc2:google_go_genproto \
		google:pprof:084b33a85f63:google_pprof/vendor/github.com/google/pprof \
		google:uuid:v1.6.0:google_uuid/vendor/github.com/google/uuid \
		grpc-ecosystem:grpc-gateway:v2.34.0:grpc_ecosystem_grpc_gateway_v2/vendor/github.com/grpc-ecosystem/grpc-gateway/v2 \
		grpc:grpc-go:v1.85.0:grpc_grpc_go/vendor/google.golang.org/grpc \
		h2non:filetype:v1.0.5:h2non_filetype/vendor/gopkg.in/h2non/filetype.v1 \
		hashicorp:errwrap:v1.1.0:hashicorp_errwrap/vendor/github.com/hashicorp/errwrap \
		hashicorp:go-multierror:v1.1.1:hashicorp_go_multierror/vendor/github.com/hashicorp/go-multierror \
		json-iterator:go:v1.1.12:json_iterator_go/vendor/github.com/json-iterator/go \
		klauspost:compress:v1.20.5:klauspost_compress/vendor/github.com/klauspost/compress \
		klauspost:cpuid:v2.4.2:klauspost_cpuid_v2/vendor/github.com/klauspost/cpuid/v2 \
		klauspost:crc32:v1.3.0:klauspost_crc32/vendor/github.com/klauspost/crc32 \
		kr:pretty:v0.3.1:kr_pretty/vendor/github.com/kr/pretty \
		kr:text:v0.2.0:kr_text/vendor/github.com/kr/text \
		lufia:plan9stats:be84dd9509a0:lufia_plan9stats/vendor/github.com/lufia/plan9stats \
		mattn:go-colorable:v0.1.16:mattn_go_colorable/vendor/github.com/mattn/go-colorable \
		mattn:go-ieproxy:v0.0.12:mattn_go_ieproxy/vendor/github.com/mattn/go-ieproxy \
		mattn:go-isatty:v0.0.24:mattn_go_isatty/vendor/github.com/mattn/go-isatty \
		mattn:go-runewidth:v0.0.31:mattn_go_runewidth/vendor/github.com/mattn/go-runewidth \
		mitchellh:go-homedir:v1.1.0:mitchellh_go_homedir/vendor/github.com/mitchellh/go-homedir \
		modern-go:concurrent:bacd9c7ef1dd:modern_go_concurrent/vendor/github.com/modern-go/concurrent \
		modern-go:reflect2:35a7c28c31ee:modern_go_reflect2/vendor/github.com/modern-go/reflect2 \
		montanaflynn:stats:v0.14.0:montanaflynn_stats/vendor/github.com/montanaflynn/stats \
		munnerz:goautoneg:a7dc8b61c822:munnerz_goautoneg/vendor/github.com/munnerz/goautoneg \
		ncw:directio:v1.0.5:ncw_directio/vendor/github.com/ncw/directio \
		pandatix:go-abnf:v0.5.5:pandatix_go_abnf/vendor/github.com/pandatix/go-abnf \
		philhofer:fwd:v1.2.1:philhofer_fwd/vendor/github.com/philhofer/fwd \
		pkg:profile:v1.7.0:pkg_profile/vendor/github.com/pkg/profile \
		pkg:xattr:v0.4.12:pkg_xattr/vendor/github.com/pkg/xattr \
		posener:complete:v1.2.3:posener_complete/vendor/github.com/posener/complete \
		power-devops:perfstat:22a1a467d9f0:power_devops_perfstat/vendor/github.com/power-devops/perfstat \
		prometheus:client_golang:v1.25.0:prometheus_client_golang/vendor/github.com/prometheus/client_golang \
		prometheus:client_model:v0.6.3:prometheus_client_model/vendor/github.com/prometheus/client_model \
		prometheus:common:v0.74.0:prometheus_common/vendor/github.com/prometheus/common \
		prometheus:procfs:v0.23.0:prometheus_procfs/vendor/github.com/prometheus/procfs \
		protocolbuffers:protobuf-go:v1.36.12:protocolbuffers_protobuf_go/vendor/google.golang.org/protobuf \
		rjeczalik:notify:v0.9.3:rjeczalik_notify/vendor/github.com/rjeczalik/notify \
		rogpeppe:go-internal:v1.16.0:rogpeppe_go_internal/vendor/github.com/rogpeppe/go-internal \
		rs:xid:v1.6.0:rs_xid/vendor/github.com/rs/xid \
		secure-io:sio-go:v0.3.1:secure_io_sio_go/vendor/github.com/secure-io/sio-go \
		shirou:gopsutil:v3.24.5:shirou_gopsutil_v3/vendor/github.com/shirou/gopsutil/v3 \
		shoenig:go-m1cpu:v0.2.4:shoenig_go_m1cpu/vendor/github.com/shoenig/go-m1cpu \
		soulteary:otterio-kits:crc64nvme/v1.1.5:soulteary_otterio_kits_crc64nvme \
		soulteary:otterio-kits:md5-simd/v1.2.3:soulteary_otterio_kits_md5_simd/vendor/github.com/soulteary/otterio-kits \
		soulteary:otterio-sdk:v7.3.4:soulteary_otterio_sdk_v7/vendor/github.com/soulteary/otterio-sdk/v7 \
		soulteary:otterio:e9c0318fda00:soulteary_otterio/vendor/github.com/soulteary/otterio \
		tinylib:msgp:v1.6.5:tinylib_msgp/vendor/github.com/tinylib/msgp \
		tklauser:go-sysconf:v0.4.0:tklauser_go_sysconf/vendor/github.com/tklauser/go-sysconf \
		tklauser:numcpus:v0.12.0:tklauser_numcpus/vendor/github.com/tklauser/numcpus \
		uber-go:multierr:v1.11.0:uber_go_multierr/vendor/go.uber.org/multierr \
		uber-go:zap:v1.28.0:uber_go_zap/vendor/go.uber.org/zap \
		urfave:cli:v3.14.0:urfave_cli_v3/vendor/github.com/urfave/cli/v3 \
		yaml:go-yaml:v3.0.6:yaml_go_yaml/vendor/go.yaml.in/yaml/v3 \
		yusufpapurcu:wmi:v1.2.4:yusufpapurcu_wmi/vendor/github.com/yusufpapurcu/wmi \
		zeebo:xxh3:v1.1.0:zeebo_xxh3/vendor/github.com/zeebo/xxh3

# go.etcd.io/etcd (three modules) and google.golang.org/genproto (two) ship several modules from
# one repository at one tag; modules2tuple emits the same distfile once per module, which the
# fetch stage refuses ("is not a directory"). One extraction each, links for the rest.
# go 1.27 refuses -mod=vendor without a vendor/modules.txt that matches go.mod, and a
# GH_TUPLE fetch produces no such file. files/modules.txt is the one `go mod vendor` wrote
# for this tag (regenerate it with the tuple when the tag moves).
post-extract:
	@${CP} ${FILESDIR}/modules.txt ${WRKSRC}/vendor/modules.txt
	@${RM} -r ${WRKSRC}/vendor/go.etcd.io/etcd/api/v3 ${WRKSRC}/vendor/go.etcd.io/etcd/client/pkg/v3 ${WRKSRC}/vendor/go.etcd.io/etcd/client/v3
	@${MKDIR} ${WRKSRC}/vendor/go.etcd.io/etcd/api ${WRKSRC}/vendor/go.etcd.io/etcd/client/pkg
	@${RLN} ${WRKSRC_etcd_io_etcd}/api ${WRKSRC}/vendor/go.etcd.io/etcd/api/v3
	@${RLN} ${WRKSRC_etcd_io_etcd}/client/pkg ${WRKSRC}/vendor/go.etcd.io/etcd/client/pkg/v3
	@${RLN} ${WRKSRC_etcd_io_etcd}/client/v3 ${WRKSRC}/vendor/go.etcd.io/etcd/client/v3
	@${RM} -r ${WRKSRC}/vendor/google.golang.org/genproto/googleapis/api ${WRKSRC}/vendor/google.golang.org/genproto/googleapis/rpc
	@${MKDIR} ${WRKSRC}/vendor/google.golang.org/genproto/googleapis
	@${RLN} ${WRKSRC_google_go_genproto}/googleapis/api ${WRKSRC}/vendor/google.golang.org/genproto/googleapis/api
	@${RLN} ${WRKSRC_google_go_genproto}/googleapis/rpc ${WRKSRC}/vendor/google.golang.org/genproto/googleapis/rpc
	@${RM} -r ${WRKSRC}/vendor/github.com/soulteary/otterio-kits/crc64nvme
	@${RLN} ${WRKSRC_soulteary_otterio_kits_crc64nvme}/crc64nvme ${WRKSRC}/vendor/github.com/soulteary/otterio-kits/crc64nvme

.include <bsd.port.mk>
