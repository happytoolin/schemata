TEXT github.com/happytoolin/velo/benchmarks/validator/mapvalue.(*LargeMap).Validate(SB) /Users/pacific/Developer/velo/benchmarks/validator/mapvalue/velo.gen.go
  velo.gen.go:368	0x10046bb70		f9400b90		MOVD 16(R28), R16									
  velo.gen.go:368	0x10046bb74		d10483f1		SUB $288, RSP, R17									
  velo.gen.go:368	0x10046bb78		eb10023f		CMP R16, R17										
  velo.gen.go:368	0x10046bb7c		54001989		BLS 204(PC)										
  velo.gen.go:368	0x10046bb80		d10683f4		SUB $416, RSP, R20									
  velo.gen.go:368	0x10046bb84		a93ffa9d		STP (R29, R30), -8(R20)									
  velo.gen.go:368	0x10046bb88		9100029f		MOVD R20, RSP										
  velo.gen.go:368	0x10046bb8c		d10023fd		SUB $8, RSP, R29									
  velo.gen.go:369	0x10046bb90		b40006a0		CBZ R0, 53(PC)										
  velo.gen.go:372	0x10046bb94		f9400004		MOVD (R0), R4										
  velo.gen.go:372	0x10046bb98		b4000064		CBZ R4, 3(PC)										
  velo.gen.go:372	0x10046bb9c		f9400082		MOVD (R4), R2										
  velo.gen.go:372	0x10046bba0		14000002		JMP 2(PC)										
  velo.gen.go:373	0x10046bba4		aa1f03e2		MOVD ZR, R2										
  velo.gen.go:369	0x10046bba8		f900d7e0		MOVD R0, 424(RSP)									
  velo.gen.go:374	0x10046bbac		f100005f		CMP $0, R2										
  velo.gen.go:374	0x10046bbb0		5400054d		BLE 42(PC)										
  velo.gen.go:373	0x10046bbb4		f9002fe2		MOVD R2, 88(RSP)									
  velo.gen.go:375	0x10046bbb8		9101e3e3		ADD $120, RSP, R3									
  velo.gen.go:375	0x10046bbbc		a9007c7f		STP (ZR, ZR), (R3)									
  velo.gen.go:375	0x10046bbc0		a9017c7f		STP (ZR, ZR), 16(R3)									
  velo.gen.go:375	0x10046bbc4		a9027c7f		STP (ZR, ZR), 32(R3)									
  velo.gen.go:375	0x10046bbc8		a9037c7f		STP (ZR, ZR), 48(R3)									
  velo.gen.go:375	0x10046bbcc		a9047c7f		STP (ZR, ZR), 64(R3)									
  velo.gen.go:375	0x10046bbd0		a9057c7f		STP (ZR, ZR), 80(R3)									
  velo.gen.go:375	0x10046bbd4		a9067c7f		STP (ZR, ZR), 96(R3)									
  velo.gen.go:375	0x10046bbd8		a9077c7f		STP (ZR, ZR), 112(R3)									
  velo.gen.go:376	0x10046bbdc		f100205f		CMP $8, R2										
  velo.gen.go:376	0x10046bbe0		b27d03e4		ORR $8, ZR, R4										
  velo.gen.go:376	0x10046bbe4		9a82c084		CSEL GT, R4, R2, R4									
  velo.gen.go:377	0x10046bbe8		5400006c		BGT 3(PC)										
  velo.gen.go:377	0x10046bbec		b27d03e1		ORR $8, ZR, R1										
  velo.gen.go:377	0x10046bbf0		14000009		JMP 9(PC)										
  velo.gen.go:378	0x10046bbf4		90002860		ADRP 5292032(PC), R0									
  velo.gen.go:378	0x10046bbf8		91214000		ADD $2128, R0, R0									
  velo.gen.go:378	0x10046bbfc		aa0203e1		MOVD R2, R1										
  velo.gen.go:378	0x10046bc00		97f0712c		CALL runtime.makeslice(SB)								
  velo.gen.go:380	0x10046bc04		aa0003e3		MOVD R0, R3										
  velo.gen.go:380	0x10046bc08		f9402fe4		MOVD 88(RSP), R4									
  velo.gen.go:380	0x10046bc0c		aa0403e1		MOVD R4, R1										
  velo.gen.go:381	0x10046bc10		f940d7e0		MOVD 424(RSP), R0									
  velo.gen.go:380	0x10046bc14		f90027e1		MOVD R1, 72(RSP)									
  velo.gen.go:380	0x10046bc18		f90023e4		MOVD R4, 64(RSP)									
  velo.gen.go:380	0x10046bc1c		f9003be3		MOVD R3, 112(RSP)									
  velo.gen.go:381	0x10046bc20		f9400001		MOVD (R0), R1										
  iter.go:27		0x10046bc24		9104e3e2		ADD $312, RSP, R2									
  iter.go:27		0x10046bc28		a9007c5f		STP (ZR, ZR), (R2)									
  iter.go:27		0x10046bc2c		a9017c5f		STP (ZR, ZR), 16(R2)									
  iter.go:27		0x10046bc30		a9027c5f		STP (ZR, ZR), 32(R2)									
  iter.go:27		0x10046bc34		a9037c5f		STP (ZR, ZR), 48(R2)									
  iter.go:27		0x10046bc38		a9047c5f		STP (ZR, ZR), 64(R2)									
  iter.go:27		0x10046bc3c		a9057c5f		STP (ZR, ZR), 80(R2)									
  iter.go:27		0x10046bc40		f0002720		ADRP 5140480(PC), R0									
  iter.go:27		0x10046bc44		91118000		ADD $1120, R0, R0									
  iter.go:27		0x10046bc48		97eed98e		CALL runtime.mapIterStart(SB)								
  iter.go:27		0x10046bc4c		aa1f03e0		MOVD ZR, R0										
  iter.go:27		0x10046bc50		b24003e1		ORR $1, ZR, R1										
  iter.go:27		0x10046bc54		14000050		JMP 80(PC)										
  velo.gen.go:396	0x10046bc58		aa1f03e1		MOVD ZR, R1										
  velo.gen.go:396	0x10046bc5c		aa1f03e2		MOVD ZR, R2										
  velo.gen.go:374	0x10046bc60		14000008		JMP 8(PC)										
  velo.gen.go:370	0x10046bc64		90002b60		ADRP 5685248(PC), R0									
  velo.gen.go:370	0x10046bc68		91116000		ADD $1112, R0, R0									
  velo.gen.go:370	0x10046bc6c		f0002381		ADRP 4665344(PC), R1									
  velo.gen.go:370	0x10046bc70		91388021		ADD $3616, R1, R1									
  velo.gen.go:370	0x10046bc74		a97ffbfd		LDP -8(RSP), (R29, R30)									
  velo.gen.go:370	0x10046bc78		910683ff		ADD $416, RSP, RSP									
  velo.gen.go:370	0x10046bc7c		d65f03c0		RET											
  velo.gen.go:396	0x10046bc80		14000006		JMP 6(PC)										
  velo.gen.go:396	0x10046bc84		f94083e4		MOVD 256(RSP), R4									
  velo.gen.go:396	0x10046bc88		91004081		ADD $16, R4, R1										
  velo.gen.go:396	0x10046bc8c		f94037e4		MOVD 104(RSP), R4									
  velo.gen.go:396	0x10046bc90		d1000482		SUB $1, R4, R2										
  velo.gen.go:398	0x10046bc94		f940d7e0		MOVD 424(RSP), R0									
  velo.gen.go:396	0x10046bc98		f100005f		CMP $0, R2										
  velo.gen.go:396	0x10046bc9c		5400062d		BLE 49(PC)										
  velo.gen.go:396	0x10046bca0		f90037e2		MOVD R2, 104(RSP)									
  velo.gen.go:396	0x10046bca4		f90083e1		MOVD R1, 256(RSP)									
  velo.gen.go:396	0x10046bca8		a9401424		LDP (R1), (R4, R5)									
  velo.gen.go:396	0x10046bcac		f90033e5		MOVD R5, 96(RSP)									
  velo.gen.go:396	0x10046bcb0		f9007fe4		MOVD R4, 248(RSP)									
  velo.gen.go:398	0x10046bcb4		a91297e4		STP (R4, R5), 296(RSP)									
  velo.gen.go:398	0x10046bcb8		f9400001		MOVD (R0), R1										
  velo.gen.go:398	0x10046bcbc		f0002720		ADRP 5140480(PC), R0									
  velo.gen.go:398	0x10046bcc0		91118000		ADD $1120, R0, R0									
  velo.gen.go:398	0x10046bcc4		9104a3e2		ADD $296, RSP, R2									
  velo.gen.go:398	0x10046bcc8		b0000323		ADRP 413696(PC), R3									
  velo.gen.go:398	0x10046bccc		91098063		ADD $608, R3, R3									
  velo.gen.go:398	0x10046bcd0		97eed954		CALL runtime.mapaccess1_fat(SB)								
  velo.gen.go:400	0x10046bcd4		a9400400		LDP (R0), (R0, R1)									
  velo.gen.go:400	0x10046bcd8		97f7457a		CALL github.com/happytoolin/velo.RuneLength(SB)						
  velo.gen.go:401	0x10046bcdc		b7f80060		TBNZ $63, R0, 3(PC)									
  velo.gen.go:401	0x10046bce0		f1000c1f		CMP $3, R0										
  velo.gen.go:401	0x10046bce4		54fffd00		BEQ -24(PC)										
  velo.gen.go:402	0x10046bce8		f9407fe0		MOVD 248(RSP), R0									
  velo.gen.go:402	0x10046bcec		f94033e1		MOVD 96(RSP), R1									
  velo.gen.go:402	0x10046bcf0		97f748e0		CALL github.com/happytoolin/velo.EscapePointerToken(SB)					
  velo.gen.go:402	0x10046bcf4		a91287e0		STP (R0, R1), 296(RSP)									
  velo.gen.go:402	0x10046bcf8		a910ffff		STP (ZR, ZR), 264(RSP)									
  velo.gen.go:402	0x10046bcfc		a911ffff		STP (ZR, ZR), 280(RSP)									
  velo.gen.go:402	0x10046bd00		a95293e3		LDP 296(RSP), (R3, R4)									
  velo.gen.go:402	0x10046bd04		aa1f03e0		MOVD ZR, R0										
  velo.gen.go:402	0x10046bd08		f0000181		ADRP 208896(PC), R1									
  velo.gen.go:402	0x10046bd0c		9118b421		ADD $1581, R1, R1									
  velo.gen.go:402	0x10046bd10		b27d03e2		ORR $8, ZR, R2										
  velo.gen.go:402	0x10046bd14		f0000145		ADRP 176128(PC), R5									
  velo.gen.go:402	0x10046bd18		912634a5		ADD $2445, R5, R5									
  velo.gen.go:402	0x10046bd1c		d28000a6		MOVD $5, R6										
  velo.gen.go:402	0x10046bd20		97eff3cc		CALL runtime.concatstring3(SB)								
  velo.gen.go:402	0x10046bd24		a91087e0		STP (R0, R1), 264(RSP)									
  velo.gen.go:402	0x10046bd28		d0000142		ADRP 172032(PC), R2									
  velo.gen.go:402	0x10046bd2c		91087c42		ADD $543, R2, R2									
  velo.gen.go:402	0x10046bd30		b24007e3		ORR $3, ZR, R3										
  velo.gen.go:402	0x10046bd34		a9118fe2		STP (R2, R3), 280(RSP)									
  velo.gen.go:402	0x10046bd38		b0002a20		ADRP 5525504(PC), R0									
  velo.gen.go:402	0x10046bd3c		9131a000		ADD $3176, R0, R0									
  velo.gen.go:402	0x10046bd40		910423e1		ADD $264, RSP, R1									
  velo.gen.go:402	0x10046bd44		97eebb23		CALL runtime.convT(SB)									
  velo.gen.go:402	0x10046bd48		aa0003e1		MOVD R0, R1										
  velo.gen.go:402	0x10046bd4c		90002b60		ADRP 5685248(PC), R0									
  velo.gen.go:402	0x10046bd50		91116000		ADD $1112, R0, R0									
  velo.gen.go:402	0x10046bd54		a97ffbfd		LDP -8(RSP), (R29, R30)									
  velo.gen.go:402	0x10046bd58		910683ff		ADD $416, RSP, RSP									
  velo.gen.go:402	0x10046bd5c		d65f03c0		RET											
  velo.gen.go:405	0x10046bd60		aa1f03e0		MOVD ZR, R0										
  velo.gen.go:405	0x10046bd64		aa1f03e1		MOVD ZR, R1										
  velo.gen.go:405	0x10046bd68		a97ffbfd		LDP -8(RSP), (R29, R30)									
  velo.gen.go:405	0x10046bd6c		910683ff		ADD $416, RSP, RSP									
  velo.gen.go:405	0x10046bd70		d65f03c0		RET											
  velo.gen.go:383	0x10046bd74		f9002be7		MOVD R7, 80(RSP)									
  iter.go:27		0x10046bd78		9104e3e0		ADD $312, RSP, R0									
  iter.go:27		0x10046bd7c		97eed95d		CALL runtime.mapIterNext(SB)								
  iter.go:28		0x10046bd80		f9402fe1		MOVD 88(RSP), R1									
  iter.go:28		0x10046bd84		f9402be0		MOVD 80(RSP), R0									
  iter.go:28		0x10046bd88		eb00003f		CMP R0, R1										
  iter.go:28		0x10046bd8c		9a9f07e2		CSET NE, R2										
  iter.go:27		0x10046bd90		aa0203e1		MOVD R2, R1										
  iter.go:27		0x10046bd94		f9409fe7		MOVD 312(RSP), R7									
  iter.go:27		0x10046bd98		b40002c7		CBZ R7, 22(PC)										
  iter.go:27		0x10046bd9c		a94020e7		LDP (R7), (R7, R8)									
  velo.gen.go:381	0x10046bda0		f100043f		CMP $1, R1										
  velo.gen.go:381	0x10046bda4		540007e1		BNE 63(PC)										
  velo.gen.go:382	0x10046bda8		f94023e5		MOVD 64(RSP), R5									
  velo.gen.go:382	0x10046bdac		eb05001f		CMP R5, R0										
  velo.gen.go:382	0x10046bdb0		54000762		BCS 59(PC)										
  velo.gen.go:382	0x10046bdb4		f9403be1		MOVD 112(RSP), R1									
  velo.gen.go:382	0x10046bdb8		8b001029		ADD R0<<4, R1, R9									
  velo.gen.go:382	0x10046bdbc		f9000528		MOVD R8, 8(R9)										
  velo.gen.go:382	0x10046bdc0		b00031fb		ADRP 6541312(PC), R27									
  velo.gen.go:382	0x10046bdc4		b94ea368		MOVWU 3744(R27), R8									
  velo.gen.go:382	0x10046bdc8		34000088		CBZW R8, 4(PC)										
  velo.gen.go:382	0x10046bdcc		f9400128		MOVD (R9), R8										
  velo.gen.go:382	0x10046bdd0		97f0847c		CALL runtime.gcWriteBarrier2(SB)							
  velo.gen.go:382	0x10046bdd4		a9002327		STP (R7, R8), (R25)									
  velo.gen.go:382	0x10046bdd8		f9000127		MOVD R7, (R9)										
  velo.gen.go:383	0x10046bddc		91000407		ADD $1, R0, R7										
  iter.go:28		0x10046bde0		f9402fe8		MOVD 88(RSP), R8									
  iter.go:28		0x10046bde4		eb07011f		CMP R7, R8										
  iter.go:28		0x10046bde8		54fffc61		BNE -29(PC)										
  iter.go:28		0x10046bdec		14000003		JMP 3(PC)										
  velo.gen.go:396	0x10046bdf0		f9403be1		MOVD 112(RSP), R1									
  velo.gen.go:388	0x10046bdf4		f94023e5		MOVD 64(RSP), R5									
  velo.gen.go:388	0x10046bdf8		f10008bf		CMP $2, R5										
  velo.gen.go:388	0x10046bdfc		540001c0		BEQ 14(PC)										
  velo.gen.go:392	0x10046be00		5400048d		BLE 36(PC)										
  sort.go:18		0x10046be04		b00023c0		ADRP 4689920(PC), R0									
  sort.go:18		0x10046be08		91088000		ADD $544, R0, R0									
  sort.go:18		0x10046be0c		dac010a7		CLZ R5, R7										
  sort.go:18		0x10046be10		b27a03e8		ORR $64, ZR, R8										
  sort.go:18		0x10046be14		cb070106		SUB R7, R8, R6										
  sort.go:18		0x10046be18		aa0503e2		MOVD R5, R2										
  sort.go:18		0x10046be1c		f94027e3		MOVD 72(RSP), R3									
  sort.go:18		0x10046be20		aa1f03e4		MOVD ZR, R4										
  sort.go:18		0x10046be24		97f28ea3		CALL slices.pdqsortOrdered[go.shape.string](SB)						
  velo.gen.go:396	0x10046be28		f9403be1		MOVD 112(RSP), R1									
  velo.gen.go:396	0x10046be2c		f94023e5		MOVD 64(RSP), R5									
  velo.gen.go:393	0x10046be30		14000018		JMP 24(PC)										
  velo.gen.go:389	0x10046be34		a9411020		LDP 16(R1), (R0, R4)									
  velo.gen.go:389	0x10046be38		a9400c22		LDP (R1), (R2, R3)									
  velo.gen.go:389	0x10046be3c		aa0403e1		MOVD R4, R1										
  velo.gen.go:389	0x10046be40		97ee5740		CALL runtime.cmpstring(SB)								
  velo.gen.go:389	0x10046be44		b6f80200		TBZ $63, R0, 16(PC)									
  velo.gen.go:390	0x10046be48		f9403be4		MOVD 112(RSP), R4									
  velo.gen.go:390	0x10046be4c		a9411885		LDP 16(R4), (R5, R6)									
  velo.gen.go:390	0x10046be50		a9402087		LDP (R4), (R7, R8)									
  velo.gen.go:390	0x10046be54		f9000486		MOVD R6, 8(R4)										
  velo.gen.go:390	0x10046be58		b00031fb		ADRP 6541312(PC), R27									
  velo.gen.go:390	0x10046be5c		b94ea366		MOVWU 3744(R27), R6									
  velo.gen.go:390	0x10046be60		340000c6		CBZW R6, 6(PC)										
  velo.gen.go:390	0x10046be64		f9400086		MOVD (R4), R6										
  velo.gen.go:390	0x10046be68		f9400889		MOVD 16(R4), R9										
  velo.gen.go:390	0x10046be6c		97f0845d		CALL runtime.gcWriteBarrier4(SB)							
  velo.gen.go:390	0x10046be70		a9001b25		STP (R5, R6), (R25)									
  velo.gen.go:390	0x10046be74		a9012727		STP (R7, R9), 16(R25)									
  velo.gen.go:390	0x10046be78		f9000085		MOVD R5, (R4)										
  velo.gen.go:390	0x10046be7c		a9012087		STP (R7, R8), 16(R4)									
  velo.gen.go:390	0x10046be80		14000002		JMP 2(PC)										
  velo.gen.go:396	0x10046be84		f9403be4		MOVD 112(RSP), R4									
  velo.gen.go:396	0x10046be88		aa0403e1		MOVD R4, R1										
  velo.gen.go:396	0x10046be8c		f94023e5		MOVD 64(RSP), R5									
  velo.gen.go:398	0x10046be90		f940d7e0		MOVD 424(RSP), R0									
  velo.gen.go:396	0x10046be94		aa0503e2		MOVD R5, R2										
  velo.gen.go:396	0x10046be98		17ffff7a		JMP -134(PC)										
  velo.gen.go:382	0x10046be9c		97f084fd		CALL runtime.panicBounds(SB)								
  velo.gen.go:381	0x10046bea0		aa0103e0		MOVD R1, R0										
  velo.gen.go:381	0x10046bea4		97ef762f		CALL runtime.panicrangestate(SB)							
  velo.gen.go:381	0x10046bea8		d503201f		NOOP											
  velo.gen.go:368	0x10046beac		f90007e0		MOVD R0, 8(RSP)										
  velo.gen.go:368	0x10046beb0		aa1e03e3		MOVD R30, R3										
  velo.gen.go:368	0x10046beb4		97f07cb3		CALL runtime.morestack_noctxt.abi0(SB)							
  velo.gen.go:368	0x10046beb8		f94007e0		MOVD 8(RSP), R0										
  velo.gen.go:368	0x10046bebc		17ffff2d		JMP github.com/happytoolin/velo/benchmarks/validator/mapvalue.(*LargeMap).Validate(SB)	
