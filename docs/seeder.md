# Database Seeder

Seeder ini akan mengisi database dengan data sample untuk development dan testing.

## Data yang Akan Dibuat

### Categories (8 data)
- Education
- Healthcare
- Environment
- Disaster Relief
- Animal Welfare
- Community Development
- Technology
- Arts & Culture

### Charities (10 data)
1. **Build a School in Rural Area** - Education
2. **Medical Equipment for Hospital** - Healthcare
3. **Ocean Cleanup Project** - Environment
4. **Flood Relief Fund** - Disaster Relief
5. **Animal Shelter Renovation** - Animal Welfare
6. **Community Garden Project** - Community Development
7. **Coding Bootcamp for Youth** - Technology
8. **Traditional Arts Preservation** - Arts & Culture
9. **Clean Water Initiative** - Environment
10. **Mental Health Support Program** - Healthcare

### Galleries
- Setiap charity akan memiliki 2-3 gallery images
- Total sekitar 20-30 gallery images

## Cara Menjalankan Seeder

### Menggunakan Makefile
```bash
make seed
```

### Menggunakan Go Langsung
```bash
go run cmd/seeder/main.go
```

### Menggunakan Script
**Windows:**
```cmd
seed.bat
```

**Linux/Mac:**
```bash
./seed.sh
```

## Prerequisites

1. Pastikan database sudah running
2. Pastikan environment variables sudah di-set di `.env`
3. Pastikan migrasi database sudah dijalankan

## Environment Variables

Pastikan file `.env` berisi:
```env
DB_HOST=localhost
DB_USER=your_username
DB_PASSWORD=your_password
DB_NAME=your_database
DB_PORT=5432
DB_SSLMODE=disable
```

## Troubleshooting

### Error: "Failed to connect to database"
- Pastikan PostgreSQL sudah running
- Cek koneksi database di `.env`
- Pastikan database sudah dibuat

### Error: "Failed to migrate database"
- Pastikan user database memiliki permission untuk create schema
- Cek log untuk detail error

### Error: "Failed to create category/charity"
- Pastikan tidak ada data duplikat
- Cek constraint database
