# Laboratoriya VPS'i (GB-8.06): haqiqiy server EMAS, shu kompyuterdagi Debian konteyneri.
# Ichida haqiqiy VPS'dagidek: systemd (PID 1), sshd, Docker Engine + compose plugin.
# Provayder serverni yaratganda sizning ochiq kalitingizni root'ga qoʻyadi: bu yerda ham shunday (ROOT_KEY).
FROM debian:trixie
ENV DEBIAN_FRONTEND=noninteractive
RUN apt-get update \
 && apt-get install -y --no-install-recommends systemd systemd-sysv dbus openssh-server ca-certificates curl gnupg iproute2 procps less openssl jq \
 && install -m 0755 -d /etc/apt/keyrings \
 && curl -fsSL https://download.docker.com/linux/debian/gpg -o /etc/apt/keyrings/docker.asc \
 && echo "deb [signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/debian trixie stable" > /etc/apt/sources.list.d/docker.list \
 && apt-get update \
 && apt-get install -y --no-install-recommends docker-ce docker-ce-cli containerd.io docker-compose-plugin \
 && rm -rf /var/lib/apt/lists/* \
 && systemctl enable ssh docker \
 && systemctl mask getty@tty1.service console-getty.service systemd-logind.service \
 && echo 'bozor-vps' > /etc/hostname
# Konteynerda kerak boʻlmagan unit: kernel modullari host'niki.
RUN systemctl mask systemd-modules-load.service
# systemd konteyner ichida ekanini shu oʻzgaruvchidan biladi.
ENV container=docker
ARG ROOT_KEY
RUN install -d -m 700 /root/.ssh && echo "$ROOT_KEY" > /root/.ssh/authorized_keys && chmod 600 /root/.ssh/authorized_keys
STOPSIGNAL SIGRTMIN+3
CMD ["/sbin/init"]
