import com.google.gson.Gson;
import com.google.gson.JsonSyntaxException;
import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;
import java.io.IOException;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.SecureRandom;
import java.sql.*;
import java.util.Base64;
import java.util.Map;
import javax.crypto.SecretKeyFactory;
import javax.crypto.spec.PBEKeySpec;

public class AuthApi {
    static final Gson gson = new Gson();
    static final String DB = "jdbc:sqlite:" + System.getenv().getOrDefault("DB_PATH", "auth.db");

    static class Credenciales {
        String correo;
        String password;
    }

    static String hash(String password, byte[] salt) throws Exception {
        PBEKeySpec spec = new PBEKeySpec(password.toCharArray(), salt, 600000, 256);
        byte[] resultado = SecretKeyFactory.getInstance("PBKDF2WithHmacSHA256").generateSecret(spec).getEncoded();
        spec.clearPassword();
        return Base64.getEncoder().encodeToString(resultado);
    }

    static void iniciarBD() throws Exception {
        try (Connection db = DriverManager.getConnection(DB); Statement sql = db.createStatement()) {
            sql.executeUpdate("CREATE TABLE IF NOT EXISTS cuentas (correo TEXT PRIMARY KEY, salt TEXT NOT NULL, password_hash TEXT NOT NULL)");
            sql.executeUpdate("CREATE TABLE IF NOT EXISTS autenticaciones (id INTEGER PRIMARY KEY AUTOINCREMENT, correo TEXT NOT NULL, valido INTEGER NOT NULL, fecha TEXT DEFAULT CURRENT_TIMESTAMP)");

            // Cuenta de prueba independiente de Users API.
            byte[] salt = new byte[16];
            new SecureRandom().nextBytes(salt);
            try (PreparedStatement p = db.prepareStatement("INSERT OR IGNORE INTO cuentas VALUES (?, ?, ?)")) {
                p.setString(1, "admin@demo.com");
                p.setString(2, Base64.getEncoder().encodeToString(salt));
                p.setString(3, hash("1234", salt));
                p.executeUpdate();
            }
        }
    }

    static void responder(HttpExchange e, int codigo, Object datos) throws IOException {
        byte[] respuesta = gson.toJson(datos).getBytes(StandardCharsets.UTF_8);
        e.getResponseHeaders().set("Content-Type", "application/json; charset=utf-8");
        e.sendResponseHeaders(codigo, respuesta.length);
        try (var salida = e.getResponseBody()) {
            salida.write(respuesta);
        }
    }

    static boolean validar(Credenciales c) throws Exception {
        boolean valido = false;
        try (Connection db = DriverManager.getConnection(DB)) {
            try (PreparedStatement p = db.prepareStatement("SELECT salt, password_hash FROM cuentas WHERE correo = ?")) {
                p.setString(1, c.correo);
                try (ResultSet fila = p.executeQuery()) {
                    if (fila.next()) {
                        byte[] salt = Base64.getDecoder().decode(fila.getString("salt"));
                        String esperado = fila.getString("password_hash");
                        valido = MessageDigest.isEqual(hash(c.password, salt).getBytes(StandardCharsets.UTF_8), esperado.getBytes(StandardCharsets.UTF_8));
                    }
                }
            }
            // Se registran los intentos, nunca la contraseña recibida.
            try (PreparedStatement p = db.prepareStatement("INSERT INTO autenticaciones (correo, valido) VALUES (?, ?)")) {
                p.setString(1, c.correo);
                p.setInt(2, valido ? 1 : 0);
                p.executeUpdate();
            }
        }
        return valido;
    }

    static void atender(HttpExchange e) throws IOException {
        String ruta = e.getRequestURI().getPath();
        String metodo = e.getRequestMethod();
        try {
            if ((ruta.equals("/") || ruta.equals("/health")) && metodo.equals("GET")) {
                responder(e, 200, Map.of("api", "Auth API", "estado", "OK"));
            } else if (ruta.equals("/login") && metodo.equals("POST")) {
                String cuerpo = new String(e.getRequestBody().readAllBytes(), StandardCharsets.UTF_8);
                Credenciales c = gson.fromJson(cuerpo, Credenciales.class);
                if (c == null || c.correo == null || c.password == null || c.correo.isBlank() || c.password.isEmpty()) {
                    responder(e, 400, Map.of("mensaje", "Ingrese correo y password"));
                    return;
                }
                boolean valido = validar(c);
                responder(e, valido ? 200 : 401, Map.of("valido", valido, "mensaje", valido ? "Credenciales validas" : "Credenciales invalidas"));
            } else {
                responder(e, 404, Map.of("mensaje", "Ruta no encontrada"));
            }
        } catch (JsonSyntaxException ex) {
            responder(e, 400, Map.of("mensaje", "JSON invalido"));
        } catch (Exception ex) {
            ex.printStackTrace();
            responder(e, 500, Map.of("mensaje", "Error interno"));
        } finally {
            e.close();
        }
    }

    public static void main(String[] args) throws Exception {
        iniciarBD();
        HttpServer server = HttpServer.create(new InetSocketAddress("0.0.0.0", 8001), 0);
        server.createContext("/", AuthApi::atender);
        server.start();
        System.out.println("Auth API en puerto 8001");
    }
}
