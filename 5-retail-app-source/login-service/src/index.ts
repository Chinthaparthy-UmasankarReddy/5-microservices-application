// src/index.ts - Secure Production Authentication Microservice
import express, { Request, Response } from 'express';
import bcrypt from 'bcryptjs';
import jwt from 'jsonwebtoken';
import winston from 'winston';

const app = express();
app.use(express.json());

// --- PRODUCTION STRUCTURED JSON LOGGING ---
const logger = winston.createLogger({
    level: process.env.LOG_LEVEL || 'info',
    format: winston.format.combine(
        winston.format.timestamp(),
        winston.format.json()
    ),
    transports: [new winston.transports.Console()]
});

// --- RUNTIME SECRETS INJECTION ---
// Production Security Rule: Private keys must never be hardcoded in the repository.
const JWT_SECRET = process.env.JWT_SECRET;
if (!JWT_SECRET) {
    logger.error("Initialization Failed: JWT_SECRET environment variable is completely unseeded.");
    process.exit(1);
}

// In-memory data store placeholder for demonstration.
// In the production Kubernetes phase, this hooks directly to your persistent storage volume/database.
const usersDatabase: Array<any> = [];

// --- REGISTRATION CONTROLLER ---
app.post('/api/v1/auth/register', async (req: Request, res: Response) => {
    const { name, username, password } = req.body;

    if (!name || !username || !password) {
        logger.warn("Registration rejected: Missing mandatory profile elements.");
        return res.status(400).json({ error: "Bad Request: Fields cannot be blank" });
    }

    try {
        // Check if user already exists
        const userExists = usersDatabase.find(u => u.username === username);
        if (userExists) {
            return res.status(409).json({ error: "Conflict: Username is already registered" });
        }

        // CRITICAL PROD REQUIREMENT: Strong Cryptographic Hashing (Salt Rounds = 10)
        // Never store raw text passwords in an enterprise database ledger.
        const hashedPassword = await bcrypt.hash(password, 10);

        const newUser = {
            id: usersDatabase.length + 1,
            name,
            username: username.toLowerCase(),
            password: hashedPassword // Securely saved hash
        };
        usersDatabase.push(newUser);

        logger.info("Successfully registered new user profile into secure ledger storage", { username });
        return res.status(201).json({ status: "SUCCESS", message: "User account established cleanly." });

    } catch (error: any) {
        logger.error("Fatal exception inside the user registration workflow loop", { error: error.message });
        return res.status(500).json({ error: "Internal Security Engine Failure" });
    }
});

// --- LOGIN/AUTHENTICATION CONTROLLER ---
app.post('/api/v1/auth/login', async (req: Request, res: Response) => {
    const { username, password } = req.body;

    if (!username || !password) {
        return res.status(400).json({ error: "Bad Request: Username and password are required" });
    }

    try {
        const user = usersDatabase.find(u => u.username === username.toLowerCase());
        if (!user) {
            logger.warn("Authentication failed: Identity record not found", { username });
            return res.status(401).json({ error: "Unauthorized: Invalid credentials" });
        }

        // Compare incoming plain-text password against the securely saved cryptographic hash
        const isPasswordValid = await bcrypt.compare(password, user.password);
        if (!isPasswordValid) {
            logger.warn("Authentication failed: Invalid credentials supplied", { username });
            return res.status(401).json({ error: "Unauthorized: Invalid credentials" });
        }

        // CRITICAL PROD REQUIREMENT: Stateless Signed Session Token Allocation
        // Issue a secure JWT token that expires in 2 hours
        const token = jwt.sign(
            { userId: user.id, username: user.username },
            JWT_SECRET,
            { expiresIn: '2h' }
        );

        logger.info("User identity verified successfully. Dispatched secure session access token", { username });
        return res.status(200).json({
            status: "SUCCESS",
            name: user.name,
            token: token
        });

    } catch (error: any) {
        logger.error("Fatal exception tracking user login security verification mapping", { error: error.message });
        return res.status(500).json({ error: "Internal Authentication Failure" });
    }
});

// --- LIVE KUBERNETES HEALTHCHECK PROBE HOOKS ---
app.get('/healthz', (req: Request, res: Response) => {
    res.status(200).json({ status: "UP", service: "login-service-app", internalPort: 8080 });
});

// Explicitly bind to 8080 internal container routing port
const PORT = process.env.PORT || 8080;
app.listen(PORT, () => {
    logger.info(`Secure Production Login Module initialized on internal port ${PORT}`, { version: "1.0.0" });
});