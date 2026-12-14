Name: omega
Version: %{omega_version}
Release: 1
Summary: System maintenance CLI
License: MIT
URL: https://github.com/lcajigasm/omega
Source0: omega
Source1: LICENSE
%global debug_package %{nil}
%global __os_install_post %{nil}

%description
Omega checks, updates and cleans a machine.

%install
install -Dm755 %{SOURCE0} %{buildroot}%{_bindir}/omega
install -Dm644 %{SOURCE1} %{buildroot}%{_datadir}/licenses/omega/LICENSE

%files
%{_bindir}/omega
%license %{_datadir}/licenses/omega/LICENSE
