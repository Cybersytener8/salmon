import datetime as dt
import ipaddress, os, secrets, sys
from pathlib import Path
root = Path(os.environ["LOCALAPPDATA"]) / "Salmon"
sys.path.insert(0, str(root / "tools"))
import qrcode
from cryptography import x509
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import rsa
from cryptography.x509.oid import NameOID, ExtendedKeyUsageOID

ip = ipaddress.ip_address(sys.argv[1])
assert ip.is_private and ip.version == 4
root.mkdir(exist_ok=True)
(root / "Inbox").mkdir(exist_ok=True)
key = rsa.generate_private_key(public_exponent=65537, key_size=2048)
now = dt.datetime.now(dt.timezone.utc)
name = x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, str(ip))])
issuer = x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, "Salmon Home " + secrets.token_hex(3))])
signer = rsa.generate_private_key(public_exponent=65537, key_size=2048)
ca = (x509.CertificateBuilder().subject_name(issuer).issuer_name(issuer)
    .public_key(signer.public_key()).serial_number(x509.random_serial_number())
    .not_valid_before(now - dt.timedelta(minutes=5)).not_valid_after(now + dt.timedelta(days=181))
    .add_extension(x509.BasicConstraints(ca=True,path_length=0),True)
    .add_extension(x509.KeyUsage(False,False,False,False,False,True,True,False,False),True)
    .add_extension(x509.SubjectKeyIdentifier.from_public_key(signer.public_key()),False)
    .sign(signer,hashes.SHA256()))
cert = (x509.CertificateBuilder().subject_name(name).issuer_name(issuer)
    .public_key(key.public_key()).serial_number(x509.random_serial_number())
    .not_valid_before(now - dt.timedelta(minutes=5)).not_valid_after(now + dt.timedelta(days=180))
    .add_extension(x509.SubjectAlternativeName([x509.IPAddress(ip)]), False)
    .add_extension(x509.ExtendedKeyUsage([ExtendedKeyUsageOID.SERVER_AUTH]), False)
    .add_extension(x509.BasicConstraints(ca=False,path_length=None),True)
    .add_extension(x509.AuthorityKeyIdentifier.from_issuer_public_key(signer.public_key()),False)
    .sign(signer, hashes.SHA256()))
del signer
(root / "Salmon.cer").write_bytes(ca.public_bytes(serialization.Encoding.DER))
qrcode.make(f"https://{ip}:8443/Salmon.cer").save(root / "Setup.png")
print(issuer.rfc4514_string(),ca.fingerprint(hashes.SHA256()).hex(":"))
pem = serialization.Encoding.PEM
(root / "cert.pem").write_bytes(cert.public_bytes(pem))
(root / "key.pem").write_bytes(key.private_bytes(pem, serialization.PrivateFormat.PKCS8, serialization.NoEncryption()))
token = (root / "token").read_text() if "--keep-token" in sys.argv else secrets.token_urlsafe(32)
(root / "token").write_text(token)
(root / "ip").write_text(str(ip))
qrcode.make(f"https://{ip}:8443/#{token}").save(root / "iPhone.png")
print(cert.fingerprint(hashes.SHA256()).hex(":"))
