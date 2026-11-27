FROM node:22.16.0-bookworm-slim
WORKDIR /app
COPY package.json .
RUN npm install --omit=dev
COPY index.js .
RUN mkdir -p /data
ENV DB_PATH=/data/products.db
EXPOSE 8003
CMD ["npm", "start"]
