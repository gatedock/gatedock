FROM php:8.3-cli-alpine
WORKDIR /app
COPY router.php /app/router.php
ENV GATEDOCK_DISCOVERY_KEY=dev-secret
EXPOSE 8092
CMD ["php", "-S", "0.0.0.0:8092", "router.php"]
