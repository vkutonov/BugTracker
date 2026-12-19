FROM nginx:stable-alpine

LABEL org.opencontainers.image.source="https://github.com/vkutonov/BugTracker"

COPY deploy/nginx/default.conf /etc/nginx/conf.d/default.conf
COPY web/*.html /srv/bug-tracker/
COPY web/css/ /srv/bug-tracker/css
COPY web/js /srv/bug-tracker/js
