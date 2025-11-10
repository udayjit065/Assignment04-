.PHONY: deb clean

VERSION ?= 1.0.0
ARCH ?= amd64

deb:
	mkdir -p build-deb/linux-security-agent-$(VERSION)/usr/bin
	mkdir -p build-deb/linux-security-agent-$(VERSION)/etc/systemd/system
	mkdir -p build-deb/linux-security-agent-$(VERSION)/DEBIAN
	
	# Build binary
	CGO_ENABLED=0 go build -o build-deb/linux-security-agent-$(VERSION)/usr/bin/linux-security-agent ../../cmd/agent
	
	# Copy debian files
	cp debian/control build-deb/linux-security-agent-$(VERSION)/DEBIAN/
	cp debian/postinst build-deb/linux-security-agent-$(VERSION)/DEBIAN/
	cp debian/prerm build-deb/linux-security-agent-$(VERSION)/DEBIAN/
	chmod 755 build-deb/linux-security-agent-$(VERSION)/DEBIAN/postinst
	chmod 755 build-deb/linux-security-agent-$(VERSION)/DEBIAN/prerm
	
	# Copy service file
	cp debian/linux-security-agent.service build-deb/linux-security-agent-$(VERSION)/etc/systemd/system/
	
	# Build package
	dpkg-deb --build build-deb/linux-security-agent-$(VERSION)
	mv build-deb/linux-security-agent-$(VERSION).deb linux-security-agent_$(VERSION)_$(ARCH).deb

clean:
	rm -rf build-deb/ *.deb
