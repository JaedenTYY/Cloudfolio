const predictable =
  /^(password|passw0rd|qwerty|qwertyuiop|letmein|welcome|cloudfolio|iloveyou|admin|abc123|1234567890|0123456789|abcdefghijklmnopqrstuvwxyz)+[0-9!@#$%^&*._-]*$/;

// Guidance only. Registration enforces the minimum in Go as well.
export function passwordStrength(password: string, email: string) {
  const length = Array.from(password.trim()).length;
  if (new TextEncoder().encode(password).length > 256)
    return { level: 1, hint: "Shorten this password to 256 bytes or fewer." };
  if (length < 15)
    return {
      level: password ? 1 : 0,
      hint: "Use at least 15 characters. Try several unrelated words.",
    };
  const text = password.trim().toLowerCase();
  const distinct = new Set(text).size;
  if (
    distinct < 4 ||
    text === email.trim().toLowerCase() ||
    predictable.test(text) ||
    (text + text).slice(1, -1).includes(text)
  )
    return {
      level: 1,
      hint: "Avoid your email, common passwords and repeated patterns.",
    };
  if (distinct < 9 || (length < 20 && distinct < 12))
    return {
      level: 2,
      hint: "Add another unrelated word for a stronger password.",
    };
  return { level: 3, hint: "Keep this password unique to CloudFolio." };
}
