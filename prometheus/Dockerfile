FROM prom/prometheus:v2.53.0
USER root
COPY prometheus.yml /etc/prometheus/prometheus.yml
RUN chmod 644 /etc/prometheus/prometheus.yml
USER 65534

