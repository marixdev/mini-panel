// The approval of a request, made in the browser. The passphrase never leaves the page: it opens the sealed key here (Argon2id and
// AES-256-GCM, the format of internal/approval/keyfile.go) and the Ed25519 signature is made here. The same file runs in Node, where
// the tests check that its signature is the one the machine accepts.
(function (root) {
  "use strict";

  const DOMAIN = "mpn-approval-v1";
  const KEY_AD = "mpn-approval-key-v1";
  // The floor and ceiling of the cost, as in the Go code: a sealed key outside them is refused, not derived.
  const MIN = { m: 64 << 10, t: 2 }, MAX = { m: 1 << 20, t: 20, p: 16 };

  const te = new TextEncoder();

  function b64d(s) {
    const bin = atob(s);
    const out = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
    return out;
  }

  function b64e(u8) {
    let s = "";
    for (let i = 0; i < u8.length; i++) s += String.fromCharCode(u8[i]);
    return btoa(s);
  }

  function concat(parts) {
    let n = 0;
    for (const p of parts) n += p.length;
    const out = new Uint8Array(n);
    let at = 0;
    for (const p of parts) { out.set(p, at); at += p.length; }
    return out;
  }

  // u16(len) || part for the four texts, then the SHA-256 of the request bytes: internal/approval.Message.
  async function message(node, nonce, job, requestBytes) {
    const parts = [];
    for (const text of [DOMAIN, node, nonce, job]) {
      const b = te.encode(text);
      parts.push(new Uint8Array([b.length >> 8, b.length & 255]), b);
    }
    parts.push(new Uint8Array(await crypto.subtle.digest("SHA-256", requestBytes)));
    return concat(parts);
  }

  function checkCost(k) {
    if (k.v !== 1 || k.kdf !== "argon2id") throw new Error("unknown kind of sealed key");
    if (k.m < MIN.m || k.t < MIN.t || k.p < 1) throw new Error("the cost of the passphrase is below the floor");
    if (k.m > MAX.m || k.t > MAX.t || k.p > MAX.p) throw new Error("the cost of the passphrase is out of range");
  }

  // Opens the sealed key and signs. The seed is wiped as soon as the signing key is made.
  async function sign(sealed, passphrase, node, nonce, job, requestBytes, argon2id) {
    checkCost(sealed);
    const salt = b64d(sealed.salt), iv = b64d(sealed.nonce), ct = b64d(sealed.ct), pub = b64d(sealed.pub);
    if (salt.length !== 32 || iv.length !== 12 || pub.length !== 32) throw new Error("the sealed key is damaged");
    const raw = await argon2id({
      password: passphrase, salt: salt, parallelism: sealed.p, iterations: sealed.t,
      memorySize: sealed.m, hashLength: 32, outputType: "binary",
    });
    const aes = await crypto.subtle.importKey("raw", raw, "AES-GCM", false, ["decrypt"]);
    raw.fill(0);
    let seed;
    try {
      seed = new Uint8Array(await crypto.subtle.decrypt(
        { name: "AES-GCM", iv: iv, additionalData: concat([te.encode(KEY_AD), pub]) }, aes, ct));
    } catch (e) {
      const err = new Error("the approval passphrase is wrong");
      err.wrongPassphrase = true;
      throw err;
    }
    if (seed.length !== 32) throw new Error("the sealed key is damaged");
    // WebCrypto takes an Ed25519 private key as PKCS#8: a fixed header and the 32-byte seed.
    const header = new Uint8Array([0x30, 0x2e, 0x02, 0x01, 0x00, 0x30, 0x05, 0x06, 0x03, 0x2b, 0x65, 0x70, 0x04, 0x22, 0x04, 0x20]);
    const pkcs8 = concat([header, seed]);
    seed.fill(0);
    const priv = await crypto.subtle.importKey("pkcs8", pkcs8, { name: "Ed25519" }, false, ["sign"]);
    pkcs8.fill(0);
    const sig = new Uint8Array(await crypto.subtle.sign({ name: "Ed25519" }, priv, await message(node, nonce, job, requestBytes)));
    return b64e(sig);
  }

  const api = { sign: sign, message: message, b64d: b64d, b64e: b64e };
  if (typeof module === "object" && module.exports) module.exports = api;
  else root.mpnSigning = api;
})(typeof globalThis !== "undefined" ? globalThis : this);
