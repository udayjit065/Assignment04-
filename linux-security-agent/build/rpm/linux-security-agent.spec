 Name: linux-security-agent
Version: 1.0.0
Release: 1%{?dist}
Summary: Linux Security Agent for CIS Benchmark compliance

License: Apache-2.0
URL: https://github.com/udayjit065/linux-security-agent
Source0: %{name}-%{version}.tar.gz

BuildRequires: golang
Requires: systemd

%description
Collects installed packages and performs CIS security configuration
checks, sending results to AWS for centralized monitoring and compliance.

%prep
%autosetup

%build
CGO_ENABLED=0 go build -o linux-security-agent ./cmd/agent

%install
install -Dpm 0755 %{name} %{buildroot}%{_bindir}/%{name}
install -Dpm 0644 build/rpm/%{name}.service %{buildroot}%{_unitdir}/%{name}.service

%post
useradd --system --shell /usr/sbin/nologin --comment "Linux Security Agent" \
        --home-dir /var/lib/%{name} %{name} 2>/dev/null || true
systemctl daemon-reload
systemctl enable %{name}.service 2>/dev/null || true
mkdir -p /etc/%{name}
chown -R %{name}:%{name} /var/lib/%{name} /etc/%{name}
chmod 750 /var/lib/%{name} /etc/%{name}

%preun
if [ $1 -eq 0 ]; then
    systemctl stop %{name}.service 2>/dev/null || true
    systemctl disable %{name}.service 2>/dev/null || true
fi

%files
%{_bindir}/%{name}
%{_unitdir}/%{name}.service
%dir /var/lib/%{name}
%dir /etc/%{name}

%changelog
* Mon Nov 7 2024 Security Team <security@example.com> - 1.0.0-1
- Initial release
