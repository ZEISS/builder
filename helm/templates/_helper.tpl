{{/*
NOTE: These helpers expect the root context. When calling them from inside a
"range" or "with" block, pass the root context explicitly, e.g.:
  {{ include "builder.selectorLabels" $ }}
The helpers below also guard against a missing .Chart/.Release/.Values so
they no longer fail with a nil pointer error.
*/}}

{{/*
Expand the name of the chart.
*/}}
{{- define "builder.name" -}}
{{- $name := "builder" }}
{{- if .Chart }}
{{- $name = .Chart.Name }}
{{- end }}
{{- if and .Values .Values.nameOverride }}
{{- $name = .Values.nameOverride }}
{{- end }}
{{- $name | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create builder default tag
*/}}
{{- define "builder.defaultTag" -}}
{{- $appVersion := "" }}
{{- if .Chart }}
{{- $appVersion = .Chart.AppVersion }}
{{- end }}
{{- $tag := "" }}
{{- if and .Values .Values.global .Values.global.image .Values.global.image.tag }}
{{- $tag = .Values.global.image.tag }}
{{- end }}
{{- default $appVersion $tag }}
{{- end -}}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "builder.fullname" -}}
{{- if and .Values .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := include "builder.name" . }}
{{- $releaseName := "" }}
{{- if .Release }}
{{- $releaseName = .Release.Name }}
{{- end }}
{{- if contains $name $releaseName }}
{{- $releaseName | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" $releaseName $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "builder.chart" -}}
{{- if .Chart }}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- include "builder.name" . }}
{{- end }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "builder.labels" -}}
helm.sh/chart: {{ include "builder.chart" . }}
{{ include "builder.selectorLabels" . }}
{{- if and .Chart .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
{{- if .Release }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "builder.selectorLabels" -}}
app.kubernetes.io/name: {{ include "builder.name" . }}
{{- if .Release }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "builder.serviceAccountName" -}}
{{- if .Values.server.serviceAccount.create }}
{{- default (include "builder.fullname" .) .Values.server.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.server.serviceAccount.name }}
{{- end }}
{{- end }}

{{/*
Common labels including global additional labels
*/}}
{{- define "builder.commonLabels" -}}
{{ include "builder.labels" . }}
{{- with .Values.global.additionalLabels }}
{{ toYaml . }}
{{- end }}
{{- end }}

{{/*
Server image reference
*/}}
{{- define "builder.server.image" -}}
{{- $repo := .Values.server.image.repository | default .Values.global.image.repository -}}
{{- $tag := .Values.server.image.tag | default (include "builder.defaultTag" .) -}}
{{- printf "%s:%s" $repo $tag -}}
{{- end }}

{{/*
Name of the chart-managed secret for inline sensitive values
*/}}
{{- define "builder.secretName" -}}
{{- printf "%s-env" (include "builder.fullname" .) -}}
{{- end }}

{{/*
Whether any inline sensitive value is set
*/}}
{{- define "builder.hasInlineSecrets" -}}
{{- if or .Values.server.database.password .Values.server.azureBlob.accountKey .Values.server.dex.clientSecret -}}
true
{{- end -}}
{{- end }}
