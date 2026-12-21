PORTNAME=	bgone
DISTVERSIONPREFIX=	v
DISTVERSION=	0.9.0
CATEGORIES=	ports-mgmt

MAINTAINER=	cpower@axonibyte.com
COMMENT=	Reactive TUI for configuring FreeBSD ports options across a build set
WWW=		https://forge.axonibyte.com/axonibyte/bgone

# The source is BSD-2-Clause-Patent; the repository's LICENSE file carries
# that text in full. The framework has no entry for the patent variant, so
# it is named here.
LICENSE=	BSD2CLAUSEPATENT
LICENSE_NAME=	BSD 2-Clause Plus Patent License
LICENSE_FILE=	${WRKSRC}/LICENSE
LICENSE_PERMS=	dist-mirror dist-sell pkg-mirror pkg-sell auto-accept

USES=		cargo
USE_GITHUB=	yes
GH_ACCOUNT=	axonibyte

CARGO_CRATES=	ahash-0.8.12 \
		allocator-api2-0.2.21 \
		anstream-1.0.0 \
		anstyle-1.0.14 \
		anstyle-parse-1.0.0 \
		anstyle-query-1.1.5 \
		anstyle-wincon-3.0.11 \
		anyhow-1.0.104 \
		bitflags-2.13.1 \
		cassowary-0.3.0 \
		castaway-0.2.4 \
		cc-1.4.0 \
		cfg-if-1.0.4 \
		clap-4.6.4 \
		clap_builder-4.6.2 \
		clap_derive-4.6.4 \
		clap_lex-1.1.0 \
		colorchoice-1.0.5 \
		compact_str-0.7.1 \
		crossbeam-deque-0.8.7 \
		crossbeam-epoch-0.9.20 \
		crossbeam-utils-0.8.22 \
		crossterm-0.27.0 \
		crossterm_winapi-0.9.1 \
		either-1.17.0 \
		equivalent-1.0.2 \
		errno-0.3.14 \
		fallible-iterator-0.3.0 \
		fallible-streaming-iterator-0.1.9 \
		find-msvc-tools-0.1.9 \
		foldhash-0.1.5 \
		hashbrown-0.14.5 \
		hashbrown-0.15.5 \
		hashbrown-0.17.1 \
		hashlink-0.9.1 \
		heck-0.5.0 \
		indexmap-2.14.0 \
		is_terminal_polyfill-1.70.2 \
		itertools-0.12.1 \
		itertools-0.13.0 \
		itoa-1.0.18 \
		libc-0.2.189 \
		libsqlite3-sys-0.28.0 \
		lock_api-0.4.14 \
		log-0.4.33 \
		lru-0.12.5 \
		memchr-2.8.3 \
		mio-0.8.11 \
		once_cell-1.21.4 \
		once_cell_polyfill-1.70.2 \
		parking_lot-0.12.5 \
		parking_lot_core-0.9.12 \
		paste-1.0.15 \
		pkg-config-0.3.33 \
		proc-macro2-1.0.107 \
		quote-1.0.47 \
		ratatui-0.26.3 \
		rayon-1.12.0 \
		rayon-core-1.13.0 \
		redox_syscall-0.5.18 \
		rusqlite-0.31.0 \
		rustversion-1.0.23 \
		ryu-1.0.23 \
		scopeguard-1.2.0 \
		serde-1.0.229 \
		serde_core-1.0.229 \
		serde_derive-1.0.229 \
		serde_json-1.0.157 \
		serde_spanned-0.6.9 \
		shlex-2.0.1 \
		signal-hook-0.3.18 \
		signal-hook-mio-0.2.5 \
		signal-hook-registry-1.4.8 \
		smallvec-1.15.2 \
		stability-0.2.1 \
		static_assertions-1.1.0 \
		strsim-0.11.1 \
		strum-0.26.3 \
		strum_macros-0.26.4 \
		syn-2.0.119 \
		syn-3.0.3 \
		toml-0.8.23 \
		toml_datetime-0.6.11 \
		toml_edit-0.22.27 \
		toml_write-0.1.2 \
		unicode-ident-1.0.24 \
		unicode-segmentation-1.13.3 \
		unicode-truncate-1.1.0 \
		unicode-width-0.1.14 \
		utf8parse-0.2.2 \
		vcpkg-0.2.15 \
		version_check-0.9.5 \
		wasi-0.11.1+wasi-snapshot-preview1 \
		winapi-0.3.9 \
		winapi-i686-pc-windows-gnu-0.4.0 \
		winapi-x86_64-pc-windows-gnu-0.4.0 \
		windows-link-0.2.1 \
		windows-sys-0.48.0 \
		windows-sys-0.61.2 \
		windows-targets-0.48.5 \
		windows_aarch64_gnullvm-0.48.5 \
		windows_aarch64_msvc-0.48.5 \
		windows_i686_gnu-0.48.5 \
		windows_i686_msvc-0.48.5 \
		windows_x86_64_gnu-0.48.5 \
		windows_x86_64_gnullvm-0.48.5 \
		windows_x86_64_msvc-0.48.5 \
		winnow-0.7.15 \
		zerocopy-0.8.55 \
		zerocopy-derive-0.8.55 \
		zmij-1.0.23

PLIST_FILES=	bin/bgone

.include <bsd.port.mk>
