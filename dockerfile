FROM nginx:alpine
COPY index.html /usr/share/nginx/html/Дуо-Герои_ FPS 3D Арена (2).html
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
