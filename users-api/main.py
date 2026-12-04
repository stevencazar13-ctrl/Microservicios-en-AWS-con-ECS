import os
import sqlite3
from contextlib import asynccontextmanager
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
import psycopg2
from psycopg2.extras import RealDictCursor

DB_ENGINE = os.getenv("DB_ENGINE", "sqlite")
DB_PATH = os.getenv("DB_PATH", "/data/users.db")
PORT = int(os.getenv("PORT", "8000"))

DB_HOST = os.getenv("DB_HOST", "")
DB_PORT = os.getenv("DB_PORT", "5432")
DB_NAME = os.getenv("DB_NAME", "users_db")
DB_USER = os.getenv("DB_USER", "postgres")
DB_PASSWORD = os.getenv("DB_PASSWORD", "")


def get_conn():
    if DB_ENGINE == "postgres":
        return psycopg2.connect(
            host=DB_HOST,
            port=DB_PORT,
            dbname=DB_NAME,
            user=DB_USER,
            password=DB_PASSWORD,
            sslmode="require",
            cursor_factory=RealDictCursor,
        )
    os.makedirs(os.path.dirname(DB_PATH), exist_ok=True)
    conn = sqlite3.connect(DB_PATH)
    conn.row_factory = sqlite3.Row
    return conn


def ph():
    return "%s" if DB_ENGINE == "postgres" else "?"


def init_db():
    conn = get_conn()
    try:
        cur = conn.cursor()
        if DB_ENGINE == "postgres":
            cur.execute(
                """
                CREATE TABLE IF NOT EXISTS users (
                    id SERIAL PRIMARY KEY,
                    name TEXT NOT NULL,
                    email TEXT UNIQUE NOT NULL
                )
                """
            )
        else:
            cur.execute(
                """
                CREATE TABLE IF NOT EXISTS users (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    name TEXT NOT NULL,
                    email TEXT UNIQUE NOT NULL
                )
                """
            )
        conn.commit()
    finally:
        conn.close()


@asynccontextmanager
async def lifespan(app: FastAPI):
    init_db()
    yield


app = FastAPI(title="Users API", lifespan=lifespan)


class UserIn(BaseModel):
    name: str
    email: str


@app.get("/health")
def health():
    return {
        "status": "ok",
        "service": "users-api",
        "db_engine": DB_ENGINE,
        "db_target": DB_NAME if DB_ENGINE == "postgres" else DB_PATH,
    }


@app.post("/users", status_code=201)
def create_user(user: UserIn):
    conn = get_conn()
    try:
        cur = conn.cursor()
        if DB_ENGINE == "postgres":
            cur.execute(
                "INSERT INTO users (name, email) VALUES (%s, %s) RETURNING id",
                (user.name, user.email),
            )
            new_id = cur.fetchone()["id"]
        else:
            cur.execute(
                "INSERT INTO users (name, email) VALUES (?, ?)",
                (user.name, user.email),
            )
            new_id = cur.lastrowid
        conn.commit()
        return {"id": new_id, "name": user.name, "email": user.email}
    except (sqlite3.IntegrityError, psycopg2.IntegrityError):
        conn.rollback()
        raise HTTPException(status_code=409, detail="Email already exists")
    finally:
        conn.close()


@app.get("/users")
def list_users():
    conn = get_conn()
    try:
        cur = conn.cursor()
        cur.execute("SELECT id, name, email FROM users")
        rows = cur.fetchall()
        return [dict(r) for r in rows]
    finally:
        conn.close()


@app.get("/users/{user_id}")
def get_user(user_id: int):
    conn = get_conn()
    try:
        cur = conn.cursor()
        cur.execute(f"SELECT id, name, email FROM users WHERE id = {ph()}", (user_id,))
        row = cur.fetchone()
        if not row:
            raise HTTPException(status_code=404, detail="User not found")
        return dict(row)
    finally:
        conn.close()


@app.put("/users/{user_id}")
def update_user(user_id: int, user: UserIn):
    conn = get_conn()
    try:
        cur = conn.cursor()
        cur.execute(
            f"UPDATE users SET name = {ph()}, email = {ph()} WHERE id = {ph()}",
            (user.name, user.email, user_id),
        )
        conn.commit()
        if cur.rowcount == 0:
            raise HTTPException(status_code=404, detail="User not found")
        return {"id": user_id, "name": user.name, "email": user.email}
    except (sqlite3.IntegrityError, psycopg2.IntegrityError):
        conn.rollback()
        raise HTTPException(status_code=409, detail="Email already exists")
    finally:
        conn.close()


@app.delete("/users/{user_id}")
def delete_user(user_id: int):
    conn = get_conn()
    try:
        cur = conn.cursor()
        cur.execute(f"DELETE FROM users WHERE id = {ph()}", (user_id,))
        conn.commit()
        if cur.rowcount == 0:
            raise HTTPException(status_code=404, detail="User not found")
        return {"deleted": True, "id": user_id}
    finally:
        conn.close()