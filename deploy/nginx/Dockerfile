FROM nginx:stable-alpine

COPY deploy/nginx/default.conf /etc/nginx/conf.d/default.conf
COPY web/*.html /srv/bug-tracker/
COPY web/css/ /srv/bug-tracker/css
COPY web/js /srv/bug-tracker/js