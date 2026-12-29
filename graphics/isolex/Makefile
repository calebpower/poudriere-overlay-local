PORTNAME=	isolex
DISTVERSION=	0.6.0
CATEGORIES=	graphics

MAINTAINER=	cpower@axonibyte.com
COMMENT=	Declarative language for icon systems, compiled to deterministic vector IR
WWW=		https://forge.axonibyte.com/axonibyte/isolex

# Source code is Blue Oak Model License 1.0.0, which the framework has no entry
# for; the repository's LICENSE carries the text in full (its specification and
# documentation grants are separate and do not cover the binary built here).
# NOTICE keeps the Apache-2.0 attributions of ttf-parser, miniz_oxide and adler2,
# which the font-tools feature links in.
LICENSE=	BLUEOAK-1.0.0
LICENSE_NAME=	Blue Oak Model License 1.0.0
LICENSE_FILE=	${WRKSRC}/LICENSE
LICENSE_PERMS=	dist-mirror dist-sell pkg-mirror pkg-sell auto-accept

USES=		cargo
USE_GITHUB=	yes
GH_ACCOUNT=	axonibyte

CARGO_CRATES=	adler2-2.0.1 \
		equivalent-1.0.2 \
		hashbrown-0.17.1 \
		indexmap-2.14.2 \
		itoa-1.0.18 \
		libm-0.2.16 \
		memchr-2.8.3 \
		miniz_oxide-0.9.1 \
		proc-macro2-1.0.107 \
		quote-1.0.47 \
		serde-1.0.229 \
		serde_core-1.0.229 \
		serde_derive-1.0.229 \
		serde_json-1.0.151 \
		syn-3.0.5 \
		ttf-parser-0.25.1 \
		unicode-ident-1.0.24 \
		zmij-1.0.23

# The repository is a workspace (the WebAssembly module and the studio core
# ride along in the same lockfile), and src/bin/battery.rs is the project's
# own test driver. Build and install the compiler alone; everything else in
# the lockfile is fetched because --frozen demands the whole lock, not because
# it is built.
CARGO_BUILD_ARGS=	--bin isolex
CARGO_INSTALL_ARGS=	--bin isolex

PLIST_FILES=	bin/isolex

.include <bsd.port.mk>
