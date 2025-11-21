{{- include "minion.labels" (dict "Chart" .Chart "Release" .Release) -}}
{{- define "minion.labels" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/part-of: minion-bank
{{- end -}}

{{- define "minion.fullname" -}}
{{ .Release.Name }}-{{ .Chart.Name }}
{{- end -}}

{{- define "minion.deployment" -}}
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ include "minion.fullname" . }}
spec:
  selector:
    matchLabels:
      app: {{ include "minion.fullname" . }}
  template:
    metadata:
      labels:
        app: {{ include "minion.fullname" . }}
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
      initContainers:
        - name: migrator
          image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"
          command: ["/usr/local/bin/goose"]
          args: ["-dir","/app/migrations","up"]
          env:
            - name: GOOSE_DRIVER
              value: "postgres"
            - name: GOOSE_DBSTRING
              {{- if .Values.secretsRef.name }}
              valueFrom:
                secretKeyRef:
                  name: "{{ .Values.secretsRef.name }}"
                  key: POSTGRES_DSN
              {{- else }}
              value: "{{ .Values.postgres.dsn | default "" }}"
              {{- end }}
      containers:
        - name: app
          image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"
          env:
            - name: HTTP_PORT
              value: "{{ .Values.service.port | toString }}"
            - name: KAFKA_BROKERS
              {{- if .Values.secretsRef.name }}
              valueFrom:
                secretKeyRef:
                  name: "{{ .Values.secretsRef.name }}"
                  key: KAFKA_BROKERS
              {{- else }}
              value: "{{ .Values.kafka.brokers }}"
              {{- end }}
            - name: KAFKA_USERNAME
              value: "{{ .Values.kafka.username }}"
            - name: KAFKA_PASSWORD
              value: "{{ .Values.kafka.password }}"
            - name: KAFKA_CLIENT_ID
              value: "{{ .Values.kafka.clientId }}"
            - name: POSTGRES_DSN
              {{- if .Values.secretsRef.name }}
              valueFrom:
                secretKeyRef:
                  name: "{{ .Values.secretsRef.name }}"
                  key: POSTGRES_DSN
              {{- else }}
              value: "{{ .Values.postgres.dsn | default "" }}"
              {{- end }}
          ports:
            - name: http
              containerPort: {{ .Values.service.port }}
---
apiVersion: v1
kind: Service
metadata:
  name: {{ include "minion.fullname" . }}
spec:
  selector:
    app: {{ include "minion.fullname" . }}
  ports:
    - name: http
      port: 80
      targetPort: {{ .Values.service.port }}
{{- end -}}


