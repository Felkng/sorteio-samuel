FROM node:20-alpine

WORKDIR /app

# Cache das dependências
COPY package*.json ./
RUN npm install

# Copiar código fonte
COPY . .

EXPOSE 3000

# Inicia o Vite dev server acessível na rede do Docker
CMD ["npm", "run", "dev"]
