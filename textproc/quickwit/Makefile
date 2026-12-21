PORTNAME=	quickwit
DISTVERSIONPREFIX=	v
DISTVERSION=	0.9.3
CATEGORIES=	textproc

MAINTAINER=	ashish@FreeBSD.org
COMMENT=	Sub-second search & analytics engine on cloud storage
WWW=		https://quickwit.io/

LICENSE=	APACHE20
LICENSE_FILE=	${WRKSRC}/LICENSE

BUILD_DEPENDS=	${LOCALBASE}/bin/protoc:devel/protobuf
LIB_DEPENDS=	libzstd.so:archivers/zstd

BROKEN_i386=	fails to build
USES=			cargo pkgconfig
USE_GITHUB=		yes
GH_ACCOUNT=		quickwit-oss
#GH_TUPLE=		quickwit-oss:rust-sasl:daca921:rust_sasl/cargo-crates/sasl2-sys
CARGO_CARGOLOCK=	${WRKSRC}/${PORTNAME}/Cargo.lock
CARGO_CARGOTOML=	${WRKSRC}/${PORTNAME}/Cargo.toml
CARGO_INSTALL_PATH=	${PORTNAME}/quickwit-cli
# 0.9 added quickwit-lambda-client and quickwit-lambda-server to the workspace default
# members; the client's build.rs downloads an AWS Lambda zip from GitHub at build time, which
# an offline build cannot do and the installed CLI does not need. Build the CLI package only.
CARGO_BUILD_ARGS=	-p quickwit-cli
# Upstream builds with `rustflags = ["--cfg", "tokio_unstable"]` in quickwit/.cargo/config.toml
# (quickwit-common uses disable_lifo_slot and tokio_metrics unstable fields). The framework
# exports RUSTFLAGS, and an environment RUSTFLAGS makes cargo ignore the config file's.
RUSTFLAGS+=	--cfg tokio_unstable

OPTIONS_DEFINE=		DOCS
OPTIONS_DEFAULT=	DOCS

post-install:
	${MKDIR} ${STAGEDIR}${ETCDIR}
	${INSTALL_DATA}	${WRKSRC}/config/quickwit.yaml ${STAGEDIR}${ETCDIR}/quickwit.yaml.sample
	${RM} -v ${STAGEDIR}${PREFIX}/bin/generate_markdown

post-install-DOCS-on:
	${MKDIR} ${STAGEDIR}${DOCSDIR}
	cd ${WRKSRC}/docs && ${COPYTREE_SHARE} . ${STAGEDIR}${DOCSDIR}

.include <bsd.port.mk>
