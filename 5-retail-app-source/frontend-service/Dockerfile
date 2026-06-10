FROM nginx:1.25-alpine
COPY index.html /usr/share/nginx/html/index.html
# Overwrite the base default config with our proxy routing definitions
COPY default.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]