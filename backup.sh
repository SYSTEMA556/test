#!/bin/bash
pg_dump "$DATABASE_URL" | aws s3 cp - s3://your-bucket/backup-$(date +%F).sql
