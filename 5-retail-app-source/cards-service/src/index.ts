// src/index.ts - Secure Production Card Tokenization Engine in TypeScript
import express, { Request, Response } from 'express';
import crypto from 'crypto';
import winston from 'winston';

const app = express();
app.use(express.json());

// --- PRODUCTION STRUCTURED JSON LOGGING ENGINE ---
const logger = winston.createLogger({
    level: process.env.LOG_LEVEL || 'info',
    format: winston.format.combine(
        winston.format.timestamp(),
        winston.format.json()
    ),
    transports: [
        new winston.transports.Console()
    ]
});

// --- CRITICAL CONFIGURATION EXTRACTION ---
const ENCRYPTION_KEY: string | undefined = process.env.CARDS_SECRET_KEY; 
const ALGORITHM = 'aes-256-gcm';

if (!ENCRYPTION_KEY || Buffer.from(ENCRYPTION_KEY, 'hex').length !== 32) {
    logger.error("Initialization Failed: CARDS_SECRET_KEY environment variable must be a valid 32-byte hex string.");
    process.exit(1);
}

const cipherKey: Buffer = Buffer.from(ENCRYPTION_KEY, 'hex');

// Define strict interfaces for incoming data
interface TokenizeRequest {
    userId: string;
    cardNumber: string;
    expiry: string;
    cvv: string;
}

// --- TOKENIZATION CONTROLLER ---
app.post('/api/v1/cards/tokenize', (req: Request<{}, {}, TokenizeRequest>, res: Response) => {
    const { userId, cardNumber, expiry, cvv } = req.body;

    // Type-safe input validation layer
    if (!userId || !cardNumber || !expiry || !cvv) {
        logger.warn("Validation Rejected: Missing mandatory card variables in payload request", { userId });
        return res.status(400).json({ error: "Bad Request: Missing payload attributes" });
    }

    try {
        // Generate a cryptographically secure, random 12-byte Initialization Vector (IV)
        const iv: Buffer = crypto.randomBytes(12);
        const cipher: crypto.CipherGCM = crypto.createCipheriv(ALGORITHM, cipherKey, iv);
        
        const targetPayload = JSON.stringify({ cardNumber, expiry, cvv });
        
        let encryptedData: string = cipher.update(targetPayload, 'utf8', 'hex');
        encryptedData += cipher.final('hex');
        
        // Generate the authentication tag required by GCM mode to prevent tampering
        const authTag: string = cipher.getAuthTag().toString('hex');

        // Form an opaque string token safe for database entry (iv:ciphertext:authTag)
        const secureDataToken = `${iv.toString('hex')}:${encryptedData}:${authTag}`;

        // Mask payment assets strictly before sending variants back to the UI
        const maskedCard = `•••• •••• •••• ${cardNumber.slice(-4)}`;

        logger.info("Successfully tokenized user payment method data profile", { 
            userId,
            action: "CARD_TOKENIZATION",
            status: "SUCCESS"
        });

        return res.status(200).json({
            status: "SUCCESS",
            maskedCard,
            tokenPayload: secureDataToken
        });

    } catch (error: any) {
        logger.error("Cryptographic engine failure or system error during cipher configuration", {
            userId,
            errorMessage: error.message
        });
        return res.status(500).json({ error: "Internal Security Engine Failure" });
    }
});

// --- LIVE HEALTHCHECK ENDPOINT FOR KUBERNETES PROBES ---
app.get('/healthz', (req: Request, res: Response) => {
    res.status(200).json({ status: "UP", service: "cards-service-app" });
});

const PORT = process.env.PORT || 8083;
app.listen(PORT, () => {
    logger.info(`Secure Production Cards TS Module initialized on port ${PORT}`, { version: "1.0.0" });
});