PORTNAME=	otterio
DISTVERSION=	2026.12.11
PORTREVISION=	1
CATEGORIES=	www

MAINTAINER=	cpower@axonibyte.com
COMMENT=	S3 compatible object storage server, fork of Apache-licensed MinIO
WWW=		https://github.com/soulteary/otterio

LICENSE=	APACHE20
LICENSE_FILE=	${WRKSRC}/LICENSE

USES=		compiler go:modules
USE_RC_SUBR=	${PORTNAME}

# Upstream publishes no release tags, so the module is a Go pseudo-version. The hash below
# is the full commit; the pseudo-version carries only its first twelve characters, and the
# full form came from the proxy's own Origin.Hash (confirmed against the GitHub API).
COMMIT_ID=	3f59796937e918630692f1482edd7dcf24440e50

GO_MODULE=	github.com/soulteary/otterio@v0.0.0-20261211135019-${COMMIT_ID:C/^(.{12}).*/\1/}
GO_TARGET=	.

# Without these the binary reports its version as "DEVELOPMENT.GOGET" -- the defaults in
# cmd/build-constants.go. Same five variables as www/minio, which this is a fork of.
GO_BUILDFLAGS=	-ldflags=' \
		-X github.com/soulteary/otterio/cmd.Version=${DISTVERSION} \
		-X github.com/soulteary/otterio/cmd.ReleaseTag=${DISTVERSION} \
		-X github.com/soulteary/otterio/cmd.CommitID=${COMMIT_ID} \
		-X github.com/soulteary/otterio/cmd.ShortCommitID=${COMMIT_ID:C|(............).*|\1|} \
		-X github.com/soulteary/otterio/cmd.GOPATH=${WRKSRC} ${STRIP} -w'

# UID_FILES and GID_FILES are lists and default to ${PORTSDIR}/UIDs and GIDs, which belong
# to the base tree -- a tree the roller replaces on every run, so an overlay cannot add to
# it. Appending the port's own file keeps the entry self-contained. On submission upstream
# this comes out and the UID gets reserved in the tree proper.
UID_FILES=	${PORTSDIR}/UIDs ${FILESDIR}/UIDs
GID_FILES=	${PORTSDIR}/GIDs ${FILESDIR}/GIDs
USERS=		${OTTERIO_USER}
GROUPS=		${OTTERIO_GROUP}

SUB_LIST=	DBDIR=${OTTERIO_DBDIR} \
		GROUP="${GROUPS}" \
		USER="${USERS}"

PLIST_FILES=	bin/${PORTNAME}

OTTERIO_USER?=	${PORTNAME}
OTTERIO_GROUP?=	${PORTNAME}
OTTERIO_DBDIR?=	/var/db/${PORTNAME}

.include <bsd.port.mk>
