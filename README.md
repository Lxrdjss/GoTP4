# GoTP4

TP4— gestion de contacts via la ligne de commande.

## Auteurs

- Mathias Detrez

## Commandes de base

### Lancer / aide

```bash
go run . --help
```

### Ajouter un contact

```bash
go run . add --first <Prénom> --last <Nom> [--email <email>] [--phone <téléphone>] [--company <société>]
```

### Lister les contacts

```bash
go run . list
```

### Mettre à jour un contact

```bash
go run . update <id> [--first <Prénom>] [--last <Nom>] [--email <email>] [--phone <téléphone>] [--company <socitété>]
```

### Supprimer un contact

```bash
go run . delete <id>
```

---

## Backend / stockage

Le fichier `config/config.yaml` définit le mode de stockage :

```yaml
type: gorm
db_path: "./crm.db"
json_path: "./contacts.json"
```

- **gorm** : utilise SQLite via GORM (persistant)
- **json** : stocke dans un fichier JSON
- **memory** : uniquement en mémoire (non persistant)

---

## Compiler et utiliser

```bash
go mod tidy
go build -o crm .
./crm --help
./crm list
```

---

## Exemple rapide

```bash
# Ajouter deux contacts
go run . add --first Mathias --last Detrez --email mathias@gmail.com
go run . add --first Arthur --last Detrez --phone 0123456789

# Lister les contacts
go run . list

# Mettre à jour le contact #1
go run . update 1 --phone 0987654321 --company "test"

# Supprimer le contact #2
go run . delete 2
```
