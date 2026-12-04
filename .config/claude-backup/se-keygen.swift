import CryptoKit
import Foundation
import Security

let charset = Array("qpzry9x8gf2tvdw0s3jn54khce6mua7l")

// BIP-173 checksum over 5-bit values.
func polymod(_ values: [UInt8]) -> UInt32 {
  let generator: [UInt32] = [0x3b6a_57b2, 0x2650_8e6d, 0x1ea1_19fa, 0x3d42_33dd, 0x2a14_62b3]
  var checksum: UInt32 = 1
  for value in values {
    let top = checksum >> 25
    checksum = (checksum & 0x1ff_ffff) << 5 ^ UInt32(value)
    for index in 0..<5 where (top >> index) & 1 == 1 {
      checksum ^= generator[index]
    }
  }
  return checksum
}

// Bech32 without the 90 character limit, as age uses it.
func bech32(_ hrp: String, _ data: Data) -> String {
  var words: [UInt8] = []
  var accumulator: UInt32 = 0
  var bits = 0
  for byte in data {
    accumulator = (accumulator << 8 | UInt32(byte)) & 0xffff
    bits += 8
    while bits >= 5 {
      bits -= 5
      words.append(UInt8(accumulator >> UInt32(bits) & 31))
    }
  }
  if bits > 0 {
    words.append(UInt8(accumulator << UInt32(5 - bits) & 31))
  }
  let hrpBytes = Array(hrp.utf8)
  let mod = polymod(hrpBytes.map { $0 >> 5 } + [0] + hrpBytes.map { $0 & 31 } + words + [0, 0, 0, 0, 0, 0]) ^ 1
  let checksum = (0..<6).map { UInt8(mod >> UInt32(5 * (5 - $0)) & 31) }
  return hrp + "1" + String((words + checksum).map { charset[Int($0)] })
}

// age-plugin-se's post-quantum identity: each key blob after its length as two big-endian bytes.
func lengthPrefixed(_ blob: Data) -> Data {
  return Data([UInt8(blob.count >> 8), UInt8(blob.count & 0xff)]) + blob
}

var error: Unmanaged<CFError>?
guard let access = SecAccessControlCreateWithFlags(nil, kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly, [.privateKeyUsage], &error) else {
  fatalError("\(error!.takeRetainedValue())")
}
let p256 = try SecureEnclave.P256.KeyAgreement.PrivateKey(accessControl: access)
let mlkem = try SecureEnclave.MLKEM768.PrivateKey(accessControl: access)
print("# Post-quantum Secure Enclave key for age-plugin-se, usable after the first unlock since boot")
print(bech32("age-plugin-se-", lengthPrefixed(p256.dataRepresentation) + lengthPrefixed(mlkem.dataRepresentation)).uppercased())
