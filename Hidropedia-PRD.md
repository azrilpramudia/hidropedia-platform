# Product Requirements Document (PRD)

# Hidropedia Platform

**Version:** 1.0\
**Status:** Planning

## 1. Product Overview

Hidropedia adalah platform edukasi digital mengenai pertanian dan
perkebunan berkelanjutan yang menyediakan artikel, learning path,
ensiklopedia tanaman, dan CMS.

## 2. Goals

-   Platform edukasi pertanian berkelanjutan.
-   Portfolio Full Stack modern.
-   CMS untuk pengelolaan konten.

## 3. Target Users

-   Pelajar
-   Mahasiswa
-   Petani
-   Komunitas hidroponik
-   Masyarakat umum
-   Admin

## 4. Core Features

### Authentication

-   Register
-   Login
-   Logout
-   Refresh Token
-   Forgot Password
-   Reset Password

### Articles

-   CRUD Artikel
-   Rich Text
-   Category & Tags
-   Search
-   Filter
-   Pagination
-   Bookmark
-   Related Articles

### Learning Path

-   Beginner
-   Intermediate
-   Advanced
-   Progress belajar

### Plant Encyclopedia

-   Informasi tanaman
-   pH
-   EC
-   Nutrisi
-   Masa panen
-   Tips perawatan

### Dashboard

-   Artikel terbaru
-   Artikel populer
-   Continue Reading
-   Bookmark
-   Statistik Admin

### Admin CMS

-   CRUD Artikel
-   CRUD Tanaman
-   CRUD Kategori
-   CRUD FAQ
-   Moderasi Komentar

## 5. Future Features

-   Newsletter
-   Achievement
-   PWA
-   AI Recommendation
-   Kalkulator Nutrisi
-   Kalkulator Jadwal Panen

## 6. Tech Stack

### Backend

-   Go
-   Chi
-   sqlc
-   pgx
-   PostgreSQL (Neon)
-   Upstash Redis
-   JWT
-   go-playground/validator
-   Swaggo
-   golang-migrate
-   Docker
-   Docker Compose
-   Makefile
-   GitHub Actions

### Frontend

-   Next.js 16
-   React 19
-   TypeScript
-   Tailwind CSS v4
-   shadcn/ui
-   TanStack Query
-   TanStack Table
-   React Hook Form
-   Zod
-   Axios
-   Zustand
-   Sonner
-   Motion
-   Lucide React

## 7. Deployment

Frontend: Cloudflare Workers / Pages

Backend: Fly.io / Railway / Google Cloud Run

Database: Neon PostgreSQL

Cache: Upstash Redis

## 8. Color Palette

  Usage            Hex
  ---------------- ---------
  Primary          #2E7D32
  Primary Hover    #1B5E20
  Secondary        #66BB6A
  Accent           #A5D6A7
  Background       #FFFFFF
  Surface          #F8FAFC
  Border           #E2E8F0
  Text             #1E293B
  Text Secondary   #64748B
  Success          #22C55E
  Warning          #F59E0B
  Error            #EF4444

## 9. Typography

-   Heading: Poppins
-   Body: Inter
-   Code: JetBrains Mono

## 10. Security

-   JWT
-   bcrypt
-   Rate Limiting
-   CORS
-   SQL Injection Protection
-   XSS Protection

## 11. SEO

-   Sitemap
-   robots.txt
-   Open Graph
-   JSON-LD
-   Dynamic Metadata

## 12. Roadmap

### Phase 1

Authentication, Landing Page, Dashboard, Articles

### Phase 2

Learning Path, Plant Encyclopedia, Bookmark, Search

### Phase 3

Admin CMS, FAQ, Contact, Analytics

### Phase 4

Achievement, Newsletter, PWA, AI Recommendation

## 13. Portfolio Highlights

-   Full Stack Go + Next.js
-   REST API
-   RBAC
-   Docker
-   CI/CD
-   Testing
-   Responsive UI
-   Clean Architecture
