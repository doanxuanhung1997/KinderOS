# KinderOS Project Context

## Project

KinderOS

Operating System for Kindergarten

---

## Current Stage

Product Design

---

## Domain

Vertical SaaS

Kindergarten Management

Vietnam

---

## Target Customer

Private Kindergarten

30~200 students

5~20 teachers

Currently using Excel

---

## Product Goal

Replace

- Excel
- Notebook
- Facebook
- Zalo

with one platform.

---

## Applications

Website

Teacher + Parent Mobile App

Backend

---

## Architecture

REST API

Go

PostgreSQL

Redis

Flutter

NextJS

---

## Product Philosophy

Simple

No ERP

No Payroll

No Warehouse

Focus on daily operation.

---

## AI

Only use AI for

- Daily Report
- Parent Chat
- Announcement

---

## Multi Tenant

Everything belongs to School.

Every table must have school_id.

---

## Current Decisions

One Mobile App

Role

Teacher

Parent

Website only for Admin.

---

## Coding Rules

No Hard Delete

Use UUID

Use UTC (store timestamps as UTC)

Timezone: 2 layers (ADR-012)

- Timestamp hiển thị theo `users.timezone`.
- Ngày nghiệp vụ dùng chung (attendance/report/billing/dashboard) neo theo `schools.timezone`.

Audit Log

Soft Delete

Pagination

created_at

updated_at

---

## Documentation

PRD

User Journey

Database

API

System Design

Roadmap
