// src/services/eventBus.js

// [CRITICAL FIX] Removed the non-existent 'NatsConnection' from the import.
import { connect, StringCodec } from 'nats.ws';

class EventBusService {
  /**
   * @private
   * @type {import('nats.ws').NatsConnection | null}
   */
  natsConnection = null;
  
  /**
   * @private
   * @type {EventBusService | null}
   */
  static instance = null;

  static getInstance() {
    if (!EventBusService.instance) {
      EventBusService.instance = new EventBusService();
    }
    return EventBusService.instance;
  }

  async connect(websocketUrl) {
    if (this.natsConnection) {
      await this.disconnect();
    }
    
    if (!websocketUrl) {
        console.warn("EventBus: WebSocket URL is empty, connection aborted.");
        return;
    }

    try {
      console.log(`EventBus: Connecting to ${websocketUrl}...`);
      // The connect function returns the connection object directly.
      this.natsConnection = await connect({
        servers: websocketUrl,
        reconnect: true,
        maxReconnectAttempts: -1,
        reconnectTimeWait: 5000,
      });
      console.log(`EventBus: Successfully connected to ${this.natsConnection.getServer()}`);
      
      (async () => {
        for await (const status of this.natsConnection.status()) {
          console.info(`EventBus: NATS status changed to ${status.type}`);
        }
      })().then();

    } catch (err) {
      console.error("EventBus: Failed to connect to NATS WebSocket:", err);
      this.natsConnection = null;
    }
  }

  async disconnect() {
    if (this.natsConnection) {
      console.log("EventBus: Disconnecting...");
      // The drain() method is preferred for graceful shutdown.
      await this.natsConnection.drain();
      this.natsConnection = null;
      console.log("EventBus: Disconnected.");
    }
  }

  subscribe(subject, callback) {
    if (!this.natsConnection) {
      console.error(`EventBus: Cannot subscribe to '${subject}'. Not connected.`);
      return { unsubscribe: () => console.warn("Cannot unsubscribe, not connected.") }; // Return a dummy subscription
    }

    const sc = StringCodec();
    const subscription = this.natsConnection.subscribe(subject, {
      callback: (err, msg) => {
        if (err) {
          console.error(`EventBus: Error in subscription for '${subject}':`, err);
          return;
        }
        try {
          const data = JSON.parse(sc.decode(msg.data));
          callback(data);
        } catch (e) {
            console.error(`EventBus: Failed to parse JSON from subject '${subject}':`, e);
        }
      },
    });
    console.log(`EventBus: Subscribed to '${subject}'`);
    return subscription;
  }
}

export const eventBus = EventBusService.getInstance();
