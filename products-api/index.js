const http = require('node:http');
const { DatabaseSync } = require('node:sqlite');

const db = new DatabaseSync(process.env.DB_PATH || 'products.db');
db.exec(`CREATE TABLE IF NOT EXISTS products (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    nombre TEXT NOT NULL,
    precio REAL NOT NULL,
    descripcion TEXT NOT NULL,
    stock INTEGER NOT NULL
)`);

function responder(res, codigo, datos) {
    res.writeHead(codigo, { 'Content-Type': 'application/json; charset=utf-8' });
    res.end(JSON.stringify(datos));
}

async function leerJSON(req) {
    let cuerpo = '';
    for await (const parte of req) cuerpo += parte;
    return JSON.parse(cuerpo);
}

function productoValido(p) {
    return p && typeof p.nombre === 'string' && p.nombre.trim() !== '' &&
        Number.isFinite(p.precio) && p.precio >= 0 &&
        typeof p.descripcion === 'string' && Number.isInteger(p.stock) && p.stock >= 0;
}

http.createServer(async (req, res) => {
    const ruta = new URL(req.url, 'http://localhost').pathname;
    const metodo = req.method;
    const coincidencia = ruta.match(/^\/products\/(\d+)$/);
    const id = coincidencia ? Number(coincidencia[1]) : null;

    try {
        if (ruta === '/' && metodo === 'GET') {
            return responder(res, 200, { api: 'Products API', estado: 'OK' });
        }
        if (ruta === '/products' && metodo === 'GET') {
            return responder(res, 200, db.prepare('SELECT * FROM products').all());
        }
        if (ruta === '/products' && metodo === 'POST') {
            const p = await leerJSON(req);
            if (!productoValido(p)) return responder(res, 400, { mensaje: 'Datos invalidos' });
            const resultado = db.prepare('INSERT INTO products (nombre, precio, descripcion, stock) VALUES (?, ?, ?, ?)')
                .run(p.nombre, p.precio, p.descripcion, p.stock);
            return responder(res, 201, { id: Number(resultado.lastInsertRowid), nombre: p.nombre, precio: p.precio, descripcion: p.descripcion, stock: p.stock });
        }
        if (id !== null && metodo === 'GET') {
            const producto = db.prepare('SELECT * FROM products WHERE id = ?').get(id);
            if (!producto) return responder(res, 404, { mensaje: 'Producto no encontrado' });
            return responder(res, 200, producto);
        }
        if (id !== null && metodo === 'PUT') {
            const p = await leerJSON(req);
            if (!productoValido(p)) return responder(res, 400, { mensaje: 'Datos invalidos' });
            const resultado = db.prepare('UPDATE products SET nombre = ?, precio = ?, descripcion = ?, stock = ? WHERE id = ?')
                .run(p.nombre, p.precio, p.descripcion, p.stock, id);
            if (!resultado.changes) return responder(res, 404, { mensaje: 'Producto no encontrado' });
            return responder(res, 200, { mensaje: 'Producto actualizado' });
        }
        if (id !== null && metodo === 'DELETE') {
            const resultado = db.prepare('DELETE FROM products WHERE id = ?').run(id);
            if (!resultado.changes) return responder(res, 404, { mensaje: 'Producto no encontrado' });
            return responder(res, 200, { mensaje: 'Producto eliminado' });
        }
        responder(res, 404, { mensaje: 'Ruta no encontrada' });
    } catch (error) {
        if (error instanceof SyntaxError) return responder(res, 400, { mensaje: 'JSON invalido' });
        console.error(error);
        responder(res, 500, { mensaje: 'Error interno' });
    }
}).listen(8003, '0.0.0.0', () => console.log('Products API en puerto 8003'));
