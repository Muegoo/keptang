FROM node:24-alpine AS build
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .

# Next.js ฝังตัวแปร NEXT_PUBLIC_* ลง client bundle ตอน `npm run build` เท่านั้น
# ไม่ใช่ตอนรัน container — ต้องรับผ่าน --build-arg แล้วตั้งเป็น ENV ก่อนถึงจะเห็นตอน build
ARG NEXT_PUBLIC_LIFF_ID
ARG NEXT_PUBLIC_API_BASE_URL
ENV NEXT_PUBLIC_LIFF_ID=$NEXT_PUBLIC_LIFF_ID
ENV NEXT_PUBLIC_API_BASE_URL=$NEXT_PUBLIC_API_BASE_URL
RUN npm run build

FROM node:24-alpine
RUN adduser -D -u 10001 app
WORKDIR /app
COPY --from=build /src/.next/standalone ./
COPY --from=build /src/.next/static ./.next/static
COPY --from=build /src/public ./public
USER app
ENV PORT=3000
ENTRYPOINT ["node", "server.js"]
