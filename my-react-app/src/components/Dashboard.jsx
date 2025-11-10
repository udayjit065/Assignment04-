import React, { useState, useEffect } from 'react';
import './Dashboard.css';

const Dashboard = () => {
  const [hosts, setHosts] = useState([]);
  const [selectedHost, setSelectedHost] = useState(null);
  const [hostData, setHostData] = useState(null);
  const [loading, setLoading] = useState(false);

  // Load mock hosts on mount
  useEffect(() => {
    fetchHosts();
  }, []);

  const fetchHosts = async () => {
    // Mocked host list
    const mockHosts = [
      { Hostname: "server-1", Timestamp: new Date().toISOString() },
      { Hostname: "server-2", Timestamp: new Date().toISOString() },
      { Hostname: "server-3", Timestamp: new Date().toISOString() },
    ];
    setHosts(mockHosts);
  };

  const fetchHostData = async (hostname) => {
    setLoading(true);
    // Simulate network delay for realism
    await new Promise((r) => setTimeout(r, 500));

    // Mocked data for selected host
    const mockData = {
      system: {
        hostname,
        os_release: "Ubuntu 22.04 LTS",
        kernel_version: "5.15.0-91-generic",
        cpu_count: 8,
      },
      packages: Array.from({ length: 15 }, (_, i) => ({
        name: `package-${i + 1}`,
        version: "1.0.0",
      })),
      cis_checks: [
        {
          id: "CIS-1.1.1",
          title: "Ensure nodev option set on /tmp partition",
          status: "pass",
          severity: "low",
          evidence: "nodev flag verified",
          remediation_steps: "No action needed",
        },
        {
          id: "CIS-1.1.2",
          title: "Ensure nosuid option set on /tmp partition",
          status: "fail",
          severity: "medium",
          evidence: "nosuid flag missing",
          remediation_steps:
            "Add nosuid flag in /etc/fstab and remount /tmp partition.",
        },
        {
          id: "CIS-1.1.3",
          title: "Ensure noexec option set on /tmp partition",
          status: "warn",
          severity: "high",
          evidence: "noexec flag missing",
          remediation_steps: "Edit /etc/fstab and add noexec option.",
        },
      ],
    };

    setHostData(mockData);
    setSelectedHost(hostname);
    setLoading(false);
  };

  return (
    <div className="dashboard">
      <header className="dashboard-header">
        <h1>Linux Security Agent Dashboard</h1>
        <button onClick={fetchHosts} className="refresh-btn">
          Refresh
        </button>
      </header>

      <div className="dashboard-container">
        {/* Left panel - Hosts list */}
        <div className="hosts-panel">
          <h2>Monitored Hosts</h2>
          <ul className="hosts-list">
            {hosts.map((host) => (
              <li
                key={host.Hostname}
                className={`host-item ${
                  selectedHost === host.Hostname ? 'active' : ''
                }`}
                onClick={() => fetchHostData(host.Hostname)}
              >
                {host.Hostname}
                <span className="last-update">
                  {new Date(host.Timestamp).toLocaleDateString()}
                </span>
              </li>
            ))}
          </ul>
        </div>

        {/* Right panel - Host details */}
        {loading ? (
          <div className="loading">Loading...</div>
        ) : hostData ? (
          <div className="details-panel">
            <h2>{selectedHost}</h2>

            {/* System Info */}
            <section className="info-section">
              <h3>System Information</h3>
              <table>
                <tbody>
                  <tr>
                    <td>Hostname:</td>
                    <td>{hostData.system.hostname}</td>
                  </tr>
                  <tr>
                    <td>OS:</td>
                    <td>{hostData.system.os_release}</td>
                  </tr>
                  <tr>
                    <td>Kernel:</td>
                    <td>{hostData.system.kernel_version}</td>
                  </tr>
                  <tr>
                    <td>CPU Count:</td>
                    <td>{hostData.system.cpu_count}</td>
                  </tr>
                </tbody>
              </table>
            </section>

            {/* Packages */}
            <section className="info-section">
              <h3>Installed Packages ({hostData.packages?.length || 0})</h3>
              <div className="packages-list">
                {hostData.packages?.slice(0, 10).map((pkg, i) => (
                  <div key={i} className="package-item">
                    {pkg.name} v{pkg.version}
                  </div>
                ))}
                {hostData.packages?.length > 10 && (
                  <p className="more">
                    ... and {hostData.packages.length - 10} more
                  </p>
                )}
              </div>
            </section>

            {/* CIS Benchmark Results */}
            <section className="info-section">
              <h3>CIS Benchmark Results</h3>
              <div className="cis-results">
                {hostData.cis_checks?.map((check, i) => (
                  <div key={i} className={`check-result ${check.status}`}>
                    <div className="check-header">
                      <span className={`status-badge ${check.status}`}>
                        {check.status.toUpperCase()}
                      </span>
                      <span className="check-id">{check.id}</span>
                      <span className="severity">{check.severity}</span>
                    </div>
                    <div className="check-title">{check.title}</div>
                    <div className="check-evidence">{check.evidence}</div>
                    {check.remediation_steps && (
                      <div className="remediation">
                        {check.remediation_steps}
                      </div>
                    )}
                  </div>
                ))}
              </div>
            </section>
          </div>
        ) : (
          <div className="placeholder-panel">
            <p>Select a host to view details.</p>
          </div>
        )}
      </div>
    </div>
  );
};

export default Dashboard;