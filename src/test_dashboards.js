const fs=require('fs'),vm=require('vm'),assert=require('assert');
const context=vm.createContext({});vm.runInContext(fs.readFileSync('src/cmd/app/dashboards.js','utf8'),context);
const test=expression=>vm.runInContext(expression,context);
context.capture={signalInfoList:[],signalDataList:[]};
for(let i=1;i<=60;i++){context.capture.signalInfoList.push({signalId:i,signalName:`Hybrid/EV Battery Cell ${i} Voltage`});context.capture.signalDataList.push({signalId:i,dataList:[{recordTime:0,data:'3.7'},{recordTime:100,data:String(3.7+i/10000)}]})}
assert.equal(test('synchronizedCellGroups(capture).length'),2);
context.capture.signalDataList[0].dataList.push({recordTime:100,data:'4.0'});
assert.equal(test('synchronizedCellGroups(capture).length'),1);
context.capture.signalDataList[1].dataList[0].data='';
assert.equal(test('synchronizedCellGroups(capture).length'),0);
context.capture.signalDataList[1].dataList[0].data='0';
assert.equal(test('synchronizedCellGroups(capture).length'),1);
assert.equal(test('exactTimeMap(numericPoints(capture,2)).get(0)'),0);
console.log('Synchronized cell groups: missing, duplicates and zero values passed');
