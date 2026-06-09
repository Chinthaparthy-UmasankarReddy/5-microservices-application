import express, { Request, Response } from 'express';
import client from 'prom-client';

const app = express();
app.use(express.json());

interface CartItem {
  productId: string;
  quantity: number;
}

interface UserCart {
  userId: string;
  items: CartItem[];
}

const activeCartsMap = new Map<string, CartItem[]>();

const cartOperationsCounter = new client.Counter({
  name: 'cart_mutations_total',
  help: 'Total events mutating user active carts instances',
  labelNames: ['operation']
});

app.get('/metrics', async (req: Request, res: Response) => {
  res.set('Content-Type', client.register.contentType);
  res.end(await client.register.metrics());
});

app.post('/api/v1/cart/add', (req: Request, res: Response) => {
  const { userId, productId, quantity }: { userId: string; productId: string; quantity: number } = req.body;

  if (!userId || !productId || quantity <= 0) {
    return res.status(400).json({ error: 'Malformed payload arguments submitted' });
  }

  let currentItems = activeCartsMap.get(userId) || [];
  const existingItemIndex = currentItems.findIndex(item => item.productId === productId);

  if (existingItemIndex > -1) {
    currentItems[existingItemIndex].quantity += quantity;
  } else {
    currentItems.push({ productId, quantity });
  }

  activeCartsMap.set(userId, currentItems);
  cartOperationsCounter.inc({ operation: 'add_item' });

  return res.status(200).json({ userId, activeCart: currentItems });
});

app.get('/api/v1/cart/:userId', (req: Request, res: Response) => {
  const userId = req.params.userId;
  const userCart = activeCartsMap.get(userId) || [];
  return res.status(200).json({ userId, items: userCart });
});

app.listen(8080, () => {
  console.log('Cards session engine live on 8080');
});