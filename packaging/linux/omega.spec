# Template RPM spec. Not built in CI. Point Source0 at a GitHub release tarball
# and fill in the version before opening a Copr or distro review.
Name:           omega
Version:        0.0.0
Release:        1%{?dist}
Summary:        AI maintenance for Linux, macOS and Windows
License:        MIT
URL:            https://github.com/lcajigasm/omega
Source0:        https://github.com/lcajigasm/omega/archive/refs/tags/v%{version}.tar.gz

%description
omega updates and cleans a machine, then diagnoses a failed step.
Ship this beside the release tarball; do not claim a Copr build until one exists.

%prep
%autosetup -n omega-%{version}

%build
# go build -trimpath -ldflags "-s -w" -o omega ./cmd/omega

%install
install -D -m 0755 omega %{buildroot}%{_bindir}/omega

%files
%{_bindir}/omega
