// Uruchamiany przez obraz mongo TYLKO przy pierwszym starcie (pusty wolumen).
// Entrypoint jest już wtedy zalogowany jako MONGO_INITDB_ROOT_USERNAME,
// więc db.auth() nie jest potrzebne.

const appUser = process.env.MONGO_APP_USER
const appPassword = process.env.MONGO_APP_PASSWORD

if (!appUser || !appPassword) {
  throw new Error(
    "Brak MONGO_APP_USER lub MONGO_APP_PASSWORD w server/.env - nie można utworzyć użytkownika aplikacji"
  )
}

const salataDb = db.getSiblingDB("salata-wiet")

salataDb.createCollection("events", {
  capped: true,
  size: 2147483648,
  max: 1000000,
})

salataDb.createCollection("users")

salataDb.createCollection("dailyuserlogs", {
  capped: true,
  size: 536870912,
  max: 100000,
})

salataDb.createCollection("eventResponses", {
  capped: true,
  size: 2147483648,
  max: 500000,
})

salataDb.createCollection("friendrequests")
salataDb.createCollection("attendees")
salataDb.createCollection("folders")
salataDb.createCollection("folderEvents")

salataDb.createUser({
  user: appUser,
  pwd: appPassword,
  roles: [{ role: "readWrite", db: "salata-wiet" }],
})

print('Database "salata-wiet" initialized with capped collections.')
