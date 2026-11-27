import hashlib
import os
import sqlite3
from contextlib import contextmanager
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field

app = FastAPI(title="Users API")
DB = os.getenv("DB_PATH", "users.db")


@contextmanager
def conexion():
    db = sqlite3.connect(DB)
    db.row_factory = sqlite3.Row
    try:
        with db:
            yield db
    finally:
        db.close()


with conexion() as db:
    db.execute("""CREATE TABLE IF NOT EXISTS users (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        nombre TEXT NOT NULL,
        correo TEXT NOT NULL UNIQUE,
        password_hash TEXT NOT NULL
    )""")


class Usuario(BaseModel):
    nombre: str = Field(min_length=1)
    correo: str = Field(min_length=1)
    password: str = Field(min_length=1)


def proteger_password(password):
    salt = os.urandom(16)
    hash_password = hashlib.pbkdf2_hmac("sha256", password.encode(), salt, 600000)
    return salt.hex() + ":" + hash_password.hex()


@app.get("/")
def inicio():
    return {"api": "Users API", "estado": "OK"}


@app.post("/users", status_code=201)
def crear(usuario: Usuario):
    try:
        with conexion() as db:
            cursor = db.execute(
                "INSERT INTO users (nombre, correo, password_hash) VALUES (?, ?, ?)",
                (usuario.nombre, usuario.correo, proteger_password(usuario.password)),
            )
            return {"id": cursor.lastrowid, "nombre": usuario.nombre, "correo": usuario.correo}
    except sqlite3.IntegrityError:
        raise HTTPException(409, "El correo ya existe")


@app.get("/users")
def listar():
    with conexion() as db:
        return [dict(fila) for fila in db.execute("SELECT id, nombre, correo FROM users")]


@app.get("/users/{id}")
def consultar(id: int):
    with conexion() as db:
        fila = db.execute("SELECT id, nombre, correo FROM users WHERE id = ?", (id,)).fetchone()
        if fila is None:
            raise HTTPException(404, "Usuario no encontrado")
        return dict(fila)


@app.put("/users/{id}")
def actualizar(id: int, usuario: Usuario):
    try:
        with conexion() as db:
            cursor = db.execute(
                "UPDATE users SET nombre = ?, correo = ?, password_hash = ? WHERE id = ?",
                (usuario.nombre, usuario.correo, proteger_password(usuario.password), id),
            )
            if cursor.rowcount == 0:
                raise HTTPException(404, "Usuario no encontrado")
            return {"id": id, "nombre": usuario.nombre, "correo": usuario.correo}
    except sqlite3.IntegrityError:
        raise HTTPException(409, "El correo ya existe")


@app.delete("/users/{id}")
def eliminar(id: int):
    with conexion() as db:
        cursor = db.execute("DELETE FROM users WHERE id = ?", (id,))
        if cursor.rowcount == 0:
            raise HTTPException(404, "Usuario no encontrado")
        return {"mensaje": "Usuario eliminado"}
