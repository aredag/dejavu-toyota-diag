"""Export a local GTSE signal inventory. Never enables diagnostic requests."""
import argparse
import hashlib
import json
from pathlib import Path
from zipfile import ZipFile


def inventory(path):
    if path.stat().st_size > 128 * 1024 * 1024:
        raise ValueError('archive exceeds 128 MiB')
    digest = hashlib.sha256(path.read_bytes()).hexdigest()
    with ZipFile(path) as archive:
        if sum(i.file_size for i in archive.infolist()) > 256 * 1024 * 1024:
            raise ValueError('expanded archive exceeds 256 MiB')
        for member in archive.infolist():
            if not member.filename.endswith('/data.json'):
                continue
            if member.file_size > 64 * 1024 * 1024:
                raise ValueError('member exceeds 64 MiB')
            record = json.loads(archive.read(member))
            if record.get('functionId') != 'DataList':
                continue
            data = record.get('data', {})
            ecu = data.get('ecuInfo', {})
            counts = {str(s.get('signalId')): len(s.get('dataList', []))
                      for s in data.get('signalDataList', [])}
            for signal in data.get('signalInfoList', []):
                sid = str(signal.get('signalId', ''))
                yield dict(archiveSha256=digest, member=member.filename,
                           ecu=ecu.get('ecuName'), signalId=sid,
                           name=signal.get('signalName'), unitNameId=signal.get('unitNameId'),
                           sampleCount=counts.get(sid, 0), evidence='local archive',
                           liveAddressVerified=False)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('directory', type=Path)
    parser.add_argument('output', type=Path, help='new local JSONL file')
    args = parser.parse_args()
    with args.output.open('x', encoding='utf-8') as output:
        for path in sorted(args.directory.rglob('*.gtse')):
            for item in inventory(path):
                output.write(json.dumps(item, ensure_ascii=False) + '\n')


if __name__ == '__main__':
    main()
